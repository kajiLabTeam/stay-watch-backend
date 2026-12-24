# 閉室日の登録

研究室が閉まっていた日（閉室日）を登録する手順。API の仕様は Swagger（`GET /docs`）で見られる。

## 閉室日とは

予測では、ある曜日に来た割合を「来た日 ÷ 開いていた日」で数える。閉まっていて誰も来られなかった日を「開いていたのに来なかった日」と数えると、来訪率が低く出る。そこで、閉室日を登録して分母から除く。

閉室日は自動では判定しない。手で登録したものだけを使う。

| 登録するもの | 例 |
| --- | --- |
| 研究室（建物）に入れなかった日 | 年末年始・夏季の一斉休業、入試期間の入構制限、停電・点検 |
| 研究室として活動しない日と決まっていた日 | 研究室で決めた休みの日 |

| 登録しないもの | 理由 |
| --- | --- |
| いつもの土日（普段から誰も来ない曜日） | 予測は曜日ごとに数えるので、普段から来ない曜日は登録しなくても 0% 近くになる |
| たまたま誰も来なかった日 | 開いていたなら「来なかった」が正しいデータ |

祝日は、研究室が閉まっていたなら登録する。開いていたなら登録しない。

登録した日は、次の 2 か所で使われる。

- backend と slackbot の予測：分母（開室日）から除く
- 検証コマンド（stay-watch-predict の `cmd/backtest`）：学習の分母から除き、その日は評価もしない

## 方法 1：Swagger UI から登録する

1. ブラウザで `<backend の URL>/docs` を開く（手元なら `http://localhost:8082/docs`）。
2. 右上の **Authorize** を押し、`ApiKeyAuth` に API キー（サーバの環境変数 `STAYWATCH_API_KEY` の値）を入れて **Authorize** を押す。
3. **POST /admin/closed-days** を開き、**Try it out** を押す。
4. Request body に日付と理由を入れて **Execute** を押す。

   ```json
   { "date": "2026-12-28", "reason": "年末年始" }
   ```

   `201` が返れば登録できている。同じ日がすでに登録されていれば `409` が返る。
5. **GET /admin/closed-days** で一覧を確かめる。

1 回の呼び出しで登録できるのは 1 日分。期間をまとめて登録するときは方法 2 を使う。

## 方法 2：コマンドで登録する

```sh
BASE=http://localhost:8082/api/v1      # backend の URL
KEY='API キー'                          # STAYWATCH_API_KEY の値

# 1 日を登録
curl -sS -X POST "$BASE/admin/closed-days" \
  -H "X-API-Key: $KEY" -H 'Content-Type: application/json' \
  -d '{"date":"2026-12-28","reason":"年末年始"}'

# 期間（12/27〜1/4）をまとめて登録
d=2026-12-27
while [ "$d" != 2027-01-05 ]; do
  curl -sS -o /dev/null -w "$d %{http_code}\n" -X POST "$BASE/admin/closed-days" \
    -H "X-API-Key: $KEY" -H 'Content-Type: application/json' \
    -d "{\"date\":\"$d\",\"reason\":\"年末年始\"}"
  d=$(date -d "$d + 1 day" +%F)
done

# 一覧
curl -sS "$BASE/admin/closed-days?from=2026-12-01&to=2027-01-31" -H "X-API-Key: $KEY"

# 削除（間違えたとき）
curl -sS -X DELETE "$BASE/admin/closed-days/2026-12-28" -H "X-API-Key: $KEY"
```

各日の行に `201`（登録した）か `409`（登録済み）が出れば問題ない。

## 方法 3：DB に直接登録する

閉室日の API が入った backend がまだサーバで動いていないとき（API が `404` を返すとき）は、DB に直接書き込む。テーブルは、新しい backend が起動したときに自動で作られる（GORM の AutoMigrate）。それより前に登録するなら、同じ形のテーブルを先に作る。

```sql
USE app;

-- テーブルがなければ作る（backend の model.ClosedDay と同じ形）
CREATE TABLE IF NOT EXISTS closed_days (
  id         bigint unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY,
  created_at datetime(3) NULL,
  updated_at datetime(3) NULL,
  date       date NOT NULL,
  reason     varchar(255),
  UNIQUE INDEX idx_closed_days_date (date)
);

-- 1 日を登録
INSERT IGNORE INTO closed_days (created_at, updated_at, date, reason)
VALUES (NOW(3), NOW(3), '2026-12-28', '年末年始');

-- 期間（12/27〜1/4）をまとめて登録
INSERT IGNORE INTO closed_days (created_at, updated_at, date, reason)
WITH RECURSIVE d AS (
  SELECT DATE('2026-12-27') AS day
  UNION ALL SELECT day + INTERVAL 1 DAY FROM d WHERE day < '2027-01-04'
)
SELECT NOW(3), NOW(3), day, '年末年始' FROM d;

-- 確認
SELECT date, reason FROM closed_days ORDER BY date;
```

`INSERT IGNORE` なので、登録済みの日は飛ばされる。

## 過去の閉室日を探す

検証コマンドの結果から、誰も在室しなかった評価日を一覧にすると、登録漏れを見つけやすい（stay-watch-predict の `cmd/backtest/brier_ci.py` の最後に出る「閉室日の候補」）。その中で実際に閉まっていた日だけを登録する。
