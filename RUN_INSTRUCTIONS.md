# 🚀 Shopping Cart - Run करने के Instructions

## Step 1: PostgreSQL Database Setup करें

### Option A: अगर PostgreSQL पहले से install है:
```sql
-- PostgreSQL में जाएं और database बनाएं
CREATE DATABASE shopping_cart;
```

### Option B: PostgreSQL install करें (अगर नहीं है):
- Windows: PostgreSQL download करें https://www.postgresql.org/download/windows/
- Install करें और password याद रखें (default: postgres)

---

## Step 2: Project Directory में जाएं

Terminal/PowerShell खोलें और नीचे command run करें:

```bash
cd "C:\Users\Lenovo\Desktop\Shopping Cart"
```

---

## Step 3: Environment File बनाएं

`.env` file बनाएं project root में:

**Windows PowerShell में:**
```powershell
Copy-Item .env.example .env
```

**या manually `.env` file बनाएं** और इसमें लिखें:
```
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=shopping_cart
DB_PORT=5432
DB_SSLMODE=disable
PORT=8080
```

⚠️ **Important:** `DB_PASSWORD` को अपने PostgreSQL password से replace करें!

---

## Step 4: Go Dependencies Install करें

```bash
go mod download
```

---

## Step 5: Sample Items Add करें (Optional)

```bash
go run scripts/seed_items.go
```

यह कुछ sample items add कर देगा (Laptop, Mouse, Keyboard, etc.)

---

## Step 6: Backend Server Start करें

**नई Terminal/PowerShell window खोलें** (पिछली को close न करें)

```bash
cd "C:\Users\Lenovo\Desktop\Shopping Cart"
go run main.go
```

✅ अगर सब ठीक है तो दिखेगा:
```
Server starting on port 8080
```

---

## Step 7: Frontend Setup करें

**एक और नई Terminal/PowerShell window खोलें**

```bash
cd "C:\Users\Lenovo\Desktop\Shopping Cart\frontend"
npm install
```

⏳ यह कुछ मिनट लेगा (first time)

---

## Step 8: Frontend Server Start करें

**उसी Terminal में** (frontend directory में):

```bash
npm start
```

✅ Browser automatically खुलेगा `http://localhost:3000` पर

---

## ✅ Final Check

आपके पास **3 Terminal windows** खुली होंगी:
1. ✅ Backend server (port 8080 पर चल रहा होगा)
2. ✅ Frontend server (port 3000 पर चल रहा होगा)

---

## 🎯 Test करें

1. Browser में जाएं: http://localhost:3000
2. **Sign Up** करें (नया username/password)
3. Login करें
4. Items देखें और Cart में add करें
5. Checkout button click करें

---

## ❌ अगर Error आए तो:

### "Failed to connect to database"
→ PostgreSQL running है? और `.env` में password सही है?

### "module not found"
→ `go mod download` फिर से run करें

### "npm: command not found"
→ Node.js install करें: https://nodejs.org/

### Port already in use
→ दूसरा application उस port पर चल रहा है, बंद करें

---

## 🛑 Server बंद करने के लिए:

हर Terminal में `Ctrl + C` press करें



