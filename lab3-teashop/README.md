# แล็บสัปดาห์ที่ 3 · สัญญาของร้านชานม

แล็บนี้ใช้ประกอบบทความ **แบบแปลนที่คนและเครื่องอ่านตรงกัน** (Web Service สัปดาห์ที่ 3)
เราจะตรวจสัญญาด้วย linter สร้างโค้ด Go จากสัญญา เขียนฟังก์ชันที่ขาด เพิ่มตัวตรวจคำขอ
และดูว่าเครื่องมือจับการเปลี่ยนแปลงที่ทำให้แอปพังได้อย่างไร

## ไฟล์ในชุดนี้

| ไฟล์ | คืออะไร | ตรงกับรูปในบทความ |
|---|---|---|
| `openapi.yaml` | สัญญาฉบับเต็ม 4 คำสั่ง ผ่านการตรวจสะอาด | 5, 7, 8, 9, 19 |
| `openapi-broken.yaml` | ฉบับที่ตั้งใจให้ผิด 4 จุด | 13 |
| `openapi-v2.yaml` | ฉบับที่เปลี่ยนชื่อช่อง `qty` เป็น `quantity` | 17, 18 |
| `.spectral.yaml` | กฎตรวจสัญญา กฎมาตรฐาน + กฎของทีม 2 ข้อ | 13 |
| `oapi-codegen.yaml` | ตั้งค่าเครื่องมือสร้างโค้ด | 14 |
| `shop.go` | ฟังก์ชันของร้าน ยังขาด `CancelOrder` | 15 |
| `main.go` | ต่อทุกอย่างเข้ากับ net/http ยังไม่มีตัวตรวจคำขอ | 16 |
| `solution/` | เฉลยข้อ 4 และข้อ 6 (เปิดดูหลังลองทำเองแล้ว) | |

คำสั่งทั้งสี่ในสัญญา

| คำสั่ง | operationId | สำเร็จ | ไม่สำเร็จ |
|---|---|---|---|
| `POST /orders` | createOrder | 201 + Location | 422 |
| `GET /orders/{id}` | getOrder | 200 | 404 |
| `PATCH /orders/{id}` | updateOrder | 200 | 404, 409, 422 |
| `POST /orders/{id}/cancellation` | cancelOrder | 201 | 404, 409 |

## สิ่งที่ต้องมีในเครื่อง

- **Go 1.25 ขึ้นไป** เพราะ oapi-codegen ต้องใช้ Go 1.25 ขึ้นไป
  ถ้าไลบรารีที่ดาวน์โหลดมาต้องใช้ Go รุ่นใหม่กว่าที่มี คำสั่ง `go` จะดาวน์โหลดรุ่นที่ต้องใช้ให้เอง
- **Node.js 18 ขึ้นไป** สำหรับ Spectral และ Redocly CLI (เรียกผ่าน `npx` ไม่ต้องติดตั้งถาวร)
- **oasdiff** สำหรับข้อ 7 ติดตั้งด้วย `go install github.com/oasdiff/oasdiff@latest`
  หรือ `brew install oasdiff`
- **curl** สำหรับลองยิงคำขอ (Windows ใช้ `curl.exe` ใน PowerShell)

---

## ข้อ 1 · อ่านสัญญาและตรวจด้วย linter

เปิด `openapi.yaml` แล้วหาห้าหัวข้อใหญ่ตามรูปที่ 5 จากนั้นตรวจ

```bash
npx @stoplight/spectral-cli lint openapi.yaml
```

ผลที่ควรได้

```
No results with a severity of 'error' found!
```

ไม่มีทั้งปัญหาร้ายแรงและคำเตือน เพราะฉบับนี้ทำตามกฎครบ

## ข้อ 2 · หาที่ผิดในสัญญา

```bash
npx @stoplight/spectral-cli lint openapi-broken.yaml
```

ผลที่ควรได้ (ตรงกับรูปที่ 13)

```
 53:19  warning  team-errors-use-problem-json  คำตอบ 4xx ควรใช้ application/problem+json
 60:14  warning  team-paths-are-nouns          ที่อยู่ควรเป็นคำนาม ไม่ใช่คำกริยา: /getOrders
 90:23    error  invalid-ref                   '#/components/schemas/Oder' does not exist
 93:11  warning  operation-operationId         Operation must have "operationId".

✖ 4 problems (1 error, 3 warnings, 0 infos, 0 hints)
```

**งาน** แก้ `openapi-broken.yaml` ให้ตรวจผ่านสะอาดเหมือนข้อ 1

- สองข้อล่างมาจากกฎมาตรฐานของ Spectral
- สองข้อบนมาจากกฎของทีมใน `.spectral.yaml` ลองเปิดดูว่าเขียนกฎอย่างไร
- ที่อยู่ `/getOrders` ควรเปลี่ยนเป็นอะไร ตามหลักการตั้งชื่อในสัปดาห์ที่แล้ว

## ข้อ 3 · สร้างโค้ด Go จากสัญญา

เพิ่มเครื่องมือเข้าโปรเจกต์ครั้งเดียว

```bash
go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
```

สร้างโค้ด แล้วให้ Go ดาวน์โหลดไลบรารีที่โค้ดต้องใช้

```bash
go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
go mod tidy
```

จะได้ไฟล์ `api/api.gen.go` **ห้ามแก้ไฟล์นี้ด้วยมือ** เพราะจะถูกเขียนทับทุกครั้งที่สร้างใหม่

ลองเปิด `api/api.gen.go` แล้วหา

- `type Order struct` ชนิดข้อมูลที่สร้างจาก schema ช่อง `drink_id` กลายเป็นอะไร
- `type StrictServerInterface interface` รายการฟังก์ชันที่ร้านต้องมี
- `GetOrder404ApplicationProblemPlusJSONResponse` ชื่อนี้ประกอบจากอะไรบ้าง

จากนั้นลองสร้างโปรแกรม

```bash
go build .
```

ผลที่ควรได้ (ตรงกับรูปที่ 15)

```
./main.go:12:34: cannot use shop (variable of type *Shop) as api.StrictServerInterface
value in argument to api.NewStrictHandler: *Shop does not implement
api.StrictServerInterface (missing method CancelOrder)
```

## ข้อ 4 · เขียน CancelOrder

เปิด `shop.go` ไปที่ท้ายไฟล์ แล้วเขียนฟังก์ชัน `CancelOrder` ตามกติกาในคอมเมนต์

- ไม่พบออเดอร์ ตอบ 404
- สถานะ `pending` หรือ `preparing` เปลี่ยนเป็น `cancelled` แล้วตอบ 201 พร้อมออเดอร์
- สถานะอื่น ตอบ 409

ดูตัวอย่างการตอบ 404 จาก `GetOrder` และ 409 จาก `UpdateOrder`
เขียนเสร็จแล้ว `go build .` ต้องผ่าน

## ข้อ 5 · เปิดร้านแล้วลองสั่ง

```bash
go run .
```

เปิดอีกหน้าต่างแล้วลองยิงคำขอทีละคำสั่ง

```bash
# สร้างออเดอร์ ได้ 201 และ Location: /orders/1025
curl -i -X POST localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{"drink_id": 42, "qty": 2, "sweetness": "less"}'

# ขอดูออเดอร์ ได้ 200
curl -i localhost:8080/orders/1025

# ขอดูออเดอร์ที่ไม่มี ได้ 404 แบบ application/problem+json
curl -i localhost:8080/orders/9

# แก้ความหวาน ได้ 200
curl -i -X PATCH localhost:8080/orders/1025 \
  -H 'Content-Type: application/json' -d '{"sweetness": "normal"}'

# ยกเลิก ได้ 201 สถานะ cancelled · ยกเลิกซ้ำ ได้ 409
curl -i -X POST localhost:8080/orders/1025/cancellation
curl -i -X POST localhost:8080/orders/1025/cancellation
```

แล้วลองส่งจำนวนแก้วที่ผิดกติกา

```bash
curl -i -X POST localhost:8080/orders \
  -H 'Content-Type: application/json' -d '{"drink_id": 42, "qty": 0}'
```

ร้านตอบ **201** และสร้างออเดอร์ 0 แก้วจริง ๆ ทั้งที่สัญญาบอกว่า qty ต้องอย่างน้อย 1
นี่คือแถวล่างสุดของรูปที่ 16 เพราะโค้ดที่สร้างแบบ strict ไม่ได้ตรวจ JSON ตาม schema ให้

## ข้อ 6 · เพิ่มตัวตรวจคำขอ

```bash
go get github.com/oapi-codegen/nethttp-middleware github.com/getkin/kin-openapi
```

แก้ `main.go` ให้

1. อ่าน `openapi.yaml` ด้วย `openapi3.NewLoader().LoadFromFile("openapi.yaml")`
2. สร้างตัวตรวจด้วย `middleware.OapiRequestValidatorWithOptions(spec, &middleware.Options{DoNotValidateServers: true})`
   (`DoNotValidateServers` ทำให้ไม่ต้องตรวจว่าคำขอส่งมาที่โดเมนไหนใน `servers`)
3. ส่ง `validator(mux)` ให้ `http.ListenAndServe` แทน `mux`

รันใหม่แล้วส่ง `qty: 0` อีกครั้ง ครั้งนี้จะได้

```
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8

request body has an error: doesn't match schema #/components/schemas/NewOrder: Error at "/qty": number must be at least 1
```

ตัวตรวจตีกลับก่อนถึงร้านแล้ว แต่ยังไม่ตรงกับสัญญา เพราะสัญญาประกาศว่าตอบ **422** แบบ `application/problem+json`

**งานต่อ** ตั้ง `ErrorHandlerWithOpts` ใน `middleware.Options` ให้ตอบ 422 แบบ problem+json
ให้ได้ผลแบบนี้

```
HTTP/1.1 422 Unprocessable Entity
Content-Type: application/problem+json

{"detail":"request body has an error: ... number must be at least 1","status":422,
 "title":"ค่าที่ส่งมาผิดกติกา","type":"https://api.shop.example/problems/invalid-input"}
```

เฉลยอยู่ใน `solution/main.go` รันเฉลยได้ด้วย `go run ./solution`

## ข้อ 7 · เมื่อสัญญาเปลี่ยนแบบทำให้แอปพัง

เทียบสัญญาสองรุ่น

```bash
oasdiff breaking openapi.yaml openapi-v2.yaml
```

ผลที่ควรได้ (ด่านที่ 2 ในรูปที่ 18)

```
7 changes: 5 error, 2 warning, 0 info
error	[new-required-request-property] ... added the new required request property 'quantity'
error	[response-required-property-removed] ... removed the required property 'qty' ...
...
```

ใน CI ใช้ `oasdiff breaking openapi.yaml openapi-v2.yaml --fail-on ERR`
ซึ่งจบด้วยรหัส 1 เมื่อพบการเปลี่ยนที่ทำให้พัง ระบบ CI จึงหยุดตรงนั้น

จากนั้นลองสร้างโค้ดจากรุ่น 2 แล้วสร้างโปรแกรม

```bash
go tool oapi-codegen -config oapi-codegen.yaml openapi-v2.yaml
go build .
```

คอมไพเลอร์จะชี้ทุกบรรทัดที่ยังใช้ชื่อ `Qty` (ตรงกับรูปที่ 17) เช่น

```
./shop.go:46:3: unknown field Qty in struct literal of type api.Order
./shop.go:93:5: o.Qty undefined (type api.Order has no field or method Qty)
```

ดูเสร็จแล้วสร้างโค้ดกลับเป็นรุ่น 1

```bash
go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
```

## ข้อ 8 · สร้างหน้าเอกสาร

```bash
npx @redocly/cli build-docs openapi.yaml -o docs.html
```

เปิด `docs.html` ในเว็บเบราว์เซอร์ แล้วหาว่าแต่ละส่วนของหน้ามาจากหัวข้อไหนในสัญญา (เทียบกับรูปที่ 19)

---

## คำถามท้ายแล็บ

1. ในข้อ 5 ร้านยอมรับ qty 0 ทั้งที่สัญญาห้าม ถ้าไม่มีข้อ 6 ทีมจะรู้ปัญหานี้ได้จากด่านไหนในรูปที่ 18
2. `openapi-v2.yaml` เปลี่ยน `info.version` เป็น 2.0.0 ไม่ใช่ 1.1.0 เพราะอะไร
3. ถ้าจะเพิ่มช่อง `note` ใน `NewOrder` โดยไม่ให้แอปรุ่นเก่าพัง ต้องเขียน schema อย่างไร
   แล้วลองรัน `oasdiff breaking` ยืนยันคำตอบ
