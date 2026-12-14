# Deployment Guide - Sistem Penggajian Konveksi Mitra Jaya

## Architecture

**Hybrid Deployment:**
- **Frontend/Static Assets**: Vercel (proxied)
- **Backend (Go)**: Railway/Render
- **Database**: Supabase (PostgreSQL)

## Prerequisites

1. **Supabase Account** - Create a new project and get connection string
2. **Railway/Render Account** - For Go backend hosting
3. **Vercel Account** - For frontend deployment

---

## Step 1: Database Setup (Supabase)

1. Create a new Supabase project
2. Go to SQL Editor and run `db/postgres_schema.sql`
3. Get your connection string from Settings → Database
   - Format: `postgresql://postgres:[password]@[host]:5432/postgres`

---

## Step 2: Backend Deployment (Railway)

### Option A: Railway

1. Install Railway CLI:
   ```bash
   npm install -g @railway/cli
   railway login
   ```

2. Create new project:
   ```bash
   railway init
   ```

3. Set environment variables:
   ```bash
   railway variables set APP_ENV=production
   railway variables set APP_PORT=8080
   railway variables set DB_HOST=[supabase-host]
   railway variables set DB_PORT=5432
   railway variables set DB_USER=postgres
   railway variables set DB_PASS=[your-supabase-password]
   railway variables set DB_NAME=postgres
   railway variables set COOKIE_SECURE=true
   ```

4. Deploy:
   ```bash
   railway up
   ```

5. Get your Railway URL (e.g., `https://your-app.railway.app`)

### Option B: Render

1. Create new Web Service on Render
2. Connect your GitHub repo
3. Set build command: `go build -o server ./cmd/web`
4. Set start command: `./server`
5. Add environment variables (same as Railway)
6. Deploy

---

## Step 3: Frontend Deployment (Vercel)

1. Install Vercel CLI:
   ```bash
   npm install -g vercel
   ```

2. Update `vercel.json`:
   - Replace `https://your-railway-backend.railway.app` with your actual Railway/Render URL

3. Deploy:
   ```bash
   vercel --prod
   ```

---

## Environment Variables Reference

| Variable | Description | Example |
|----------|-------------|---------|
| `APP_ENV` | Environment | `production` |
| `APP_PORT` | Server port | `8080` |
| `DB_HOST` | Supabase host | `db.xxx.supabase.co` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASS` | Database password | `your-password` |
| `DB_NAME` | Database name | `postgres` |
| `COOKIE_SECURE` | Use secure cookies | `true` |

---

## Features

### ✅ Auto-Validation
- Attendance records auto-validate 1 hour after shift ends
- Runs every 15 minutes in background
- Status changes from `menunggu` → `disetujui`

### ✅ Modern UI
- Professional SaaS-like design
- Mobile responsive
- Clean typography (Inter font)
- Consistent design system

### ✅ PostgreSQL Migration
- Fully migrated from MySQL to PostgreSQL
- Compatible with Supabase
- Updated error handling for Postgres constraints

---

## Testing Locally

1. Set up local `.env`:
   ```env
   APP_ENV=development
   APP_PORT=8080
   DB_HOST=your-supabase-host
   DB_PORT=5432
   DB_USER=postgres
   DB_PASS=your-password
   DB_NAME=postgres
   COOKIE_SECURE=false
   ```

2. Run:
   ```bash
   go run cmd/web/main.go
   ```

3. Visit `http://localhost:8080`

---

## Troubleshooting

### Database Connection Issues
- Verify Supabase connection string
- Check if IP is whitelisted in Supabase (add `0.0.0.0/0` for Railway/Render)

### Auto-Validation Not Working
- Check logs for `[AutoValidate]` entries
- Verify timezone settings match your location
- Ensure database connection is stable

### Vercel Static Assets
- Verify `vercel.json` routes point to correct backend URL
- Check CORS settings if needed

---

## Security Notes

- Always use `COOKIE_SECURE=true` in production
- Keep database credentials secure (use environment variables)
- Regularly update dependencies: `go get -u ./...`
- Review Supabase access policies

---

## Support

For issues or questions, check:
1. Railway/Render deployment logs
2. Supabase logs (Database → Logs)
3. Vercel deployment logs
