# ⚡ Quick Start - Terminal Commands

## 📋 Step-by-Step Commands (कॉपी-पेस्ट करें):

### 1️⃣ पहले Database बनाएं (PostgreSQL में):
```
psql -U postgres
```
फिर यह command:
```sql
CREATE DATABASE shopping_cart;
\q
```

---

### 2️⃣ Project Directory में जाएं:
```powershell
cd "C:\Users\Lenovo\Desktop\Shopping Cart"
```

---

### 3️⃣ .env file में अपना PostgreSQL password डालें:
File खोलें: `.env`
Line 3 में: `DB_PASSWORD=postgres` को अपने password से replace करें

---

### 4️⃣ Go Dependencies Install करें:
```bash
go mod download
```

---

### 5️⃣ Sample Items Add करें (Optional):
```bash
go run scripts/seed_items.go
```

---

### 6️⃣ Backend Start करें (पहली Terminal):
```bash
go run main.go
```
✅ दिखेगा: `Server starting on port 8080`

---

### 7️⃣ Frontend Setup करें (दूसरी Terminal खोलें):
```powershell
cd "C:\Users\Lenovo\Desktop\Shopping Cart\frontend"
npm install
```

---

### 8️⃣ Frontend Start करें (उसी Terminal में):
```bash
npm start
```
✅ Browser में खुलेगा: http://localhost:3000

---

## ✅ Complete! 

अब दोनों servers चल रहे हैं:
- Backend: http://localhost:8080
- Frontend: http://localhost:3000

**Browser में test करें!**



