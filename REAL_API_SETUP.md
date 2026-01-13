# Real API Integration Setup Guide

## Overview

The system now supports **real geospatial APIs** to fetch actual water bodies and population data instead of mock data.

### What's Changed

| Feature | Mock Mode | Real API Mode |
|---------|-----------|---------------|
| Water Bodies | Simulated patterns | **OpenStreetMap Overpass API** |
| Population | Trig functions | **GeoNames API** |
| Water Body Names | Generic | **Actual river/lake names** |
| Sensitivity | Estimated | **Based on drinking water sources** |
| Distance | Approximate | **Haversine calculation** |

---

## Step 1: Get Free API Keys

### GeoNames API (Required for Population Data)

1. **Register at GeoNames**:
   - Go to: https://www.geonames.org/login
   - Create a free account
   - Verify your email

2. **Enable Web Services**:
   - Login to your account
   - Go to: https://www.geonames.org/manageaccount
   - Click **"Click here to enable"** under "Free Web Services"
   - Your username is your API key

3. **Limits**:
   - Free tier: 20,000 requests/day
   - 1000 requests/hour
   - More than enough for testing

### OpenStreetMap Overpass API (No Key Required)

- **No registration needed!**
- Public API: `https://overpass-api.de/api/interpreter`
- Rate limit: ~2 requests/second
- Alternative mirrors available if needed

---

## Step 2: Configure Environment Variables

### Option A: Export in Terminal (Temporary)

```bash
# Enable real APIs
export USE_REAL_APIS=true

# Set your GeoNames username
export GEONAMES_API_KEY=your_username_here

# Optional: change port
export PORT=8080
```

### Option B: Create .env File (Persistent)

```bash
# Create .env file in project root
cat > .env << EOF
USE_REAL_APIS=true
GEONAMES_API_KEY=your_username_here
PORT=8080
ENVIRONMENT=development
EOF
```

**Note**: You'll need to install a package to load .env files:

```bash
go get github.com/joho/godotenv
```

Then add to `main.go`:
```go
import "github.com/joho/godotenv"

func main() {
    // Load .env file
    godotenv.Load()
    
    // ... rest of code
}
```

---

## Step 3: Run with Real APIs

```bash
# Set environment variables
export USE_REAL_APIS=true
export GEONAMES_API_KEY=your_username

# Run server
cd cmd/server
go run main.go
```

**Expected Output:**
```
=================================================
Water Risk Assessment API
=================================================
Mode: development
Using Real APIs: true
✓ OpenStreetMap Overpass API (Water Bodies)
✓ GeoNames API (Population Data)
=================================================

Starting server on port 8080...
```

---

## Step 4: Test Real API Calls

### Test 1: Delhi, India (Yamuna River)

**Location**: Near Yamuna River, a major drinking water source

```bash
curl -X POST http://localhost:8080/api/v1/assess \
  -H "Content-Type: application/json" \
  -d '{
    "industry_type": "textile",
    "latitude": 28.6139,
    "longitude": 77.2090,
    "water_usage_m3": 450,
    "treatment_type": "primary"
  }'
```

**Expected Real Data**:
```json
{
  "location_context": {
    "nearby_water_bodies": [
      {
        "name": "Yamuna",
        "type": "river",
        "distance_km": 1.2,
        "sensitivity": "high"
      },
      {
        "name": "Najafgarh drain",
        "type": "canal",
        "distance_km": 3.5,
        "sensitivity": "medium"
      }
    ],
    "population_density": 11312
  }
}
```

### Test 2: New York, USA (Hudson River)

```bash
curl -X POST http://localhost:8080/api/v1/assess \
  -H "Content-Type: application/json" \
  -d '{
    "industry_type": "chemical",
    "latitude": 40.7128,
    "longitude": -74.0060,
    "water_usage_m3": 600,
    "treatment_type": "secondary"
  }'
```

**Expected**: Hudson River will appear in nearby_water_bodies

### Test 3: London, UK (Thames River)

```bash
curl -X POST http://localhost:8080/api/v1/assess \
  -H "Content-Type: application/json" \
  -d '{
    "industry_type": "pharmaceutical",
    "latitude": 51.5074,
    "longitude": -0.1278,
    "water_usage_m3": 300,
    "treatment_type": "tertiary"
  }'
```

**Expected**: Thames River (high sensitivity drinking water source)

---

## Step 5: Compare Mock vs Real Data

Run the same request in both modes:

### Mock Mode
```bash
export USE_REAL_APIS=false
go run cmd/server/main.go
```

Request → Generic "Mock River Basin"

### Real Mode
```bash
export USE_REAL_APIS=true
go run cmd/server/main.go
```

Request → Actual river names from OpenStreetMap

---

## Understanding Real API Responses

### Water Body Sensitivity Determination

The system determines sensitivity based on:

1. **Name matching** - Known drinking water sources:
   - Ganges, Yamuna, Thames, Mississippi, Colorado River
   - Any reservoir or water supply

2. **Water body type**:
   - Rivers: HIGH (often used for water supply)
   - Reservoirs: HIGH (water storage)
   - Lakes: MEDIUM
   - Streams: LOW

3. **Protected status** (from OSM tags):
   - `protected_area=*`: HIGH
   - `designation=*`: HIGH

### Population Density Calculation

From GeoNames API:
1. Finds nearest populated places (up to 50km radius)
2. Gets actual population counts
3. Estimates density based on:
   - Population size of nearest city
   - Distance from coordinates
   - Urban classification heuristics

**Examples**:
- Near 1M+ population city: 3000-6000 people/km²
- Near 100K city: 1500-4000 people/km²
- Near 10K town: 500-2000 people/km²
- Rural/Village: 50-500 people/km²

---

## API Rate Limits & Best Practices

### OpenStreetMap Overpass

**Limits**:
- ~2 requests per second
- Timeout: 25 seconds per query
- Search radius: 10km (configurable)

**Best Practices**:
```go
// Add retry logic for production
func (a *WaterBodyAdapter) fetchWithRetry(ctx context.Context, lat, lon float64) {
    maxRetries := 3
    for i := 0; i < maxRetries; i++ {
        data, err := a.realFetch(ctx, lat, lon, 10.0)
        if err == nil {
            return data, nil
        }
        time.Sleep(time.Second * 2) // Wait before retry
    }
}
```

### GeoNames API

**Limits**:
- 20,000 requests/day (free)
- 1000 requests/hour
- 2000 requests/hour (premium)

**Best Practices**:
- Cache responses by coordinate grid (10km cells)
- Implement request queue for high traffic

---

## Troubleshooting

### Issue 1: GeoNames Returns Empty Results

**Error**: `"geonames":[]`

**Solutions**:
1. Verify API key is enabled:
   - Login to geonames.org
   - Go to "Manage Account"
   - Ensure web services are enabled

2. Check daily limit:
   - Free tier: 20,000/day
   - Check your account dashboard

3. Test API directly:
```bash
curl "http://api.geonames.org/findNearbyPlaceNameJSON?lat=28.6139&lng=77.2090&username=YOUR_USERNAME"
```

### Issue 2: Overpass API Timeout

**Error**: `overpass API request failed: timeout`

**Solutions**:
1. Reduce search radius in code:
```go
return a.realFetch(ctx, lat, lon, 5.0) // Reduce from 10km to 5km
```

2. Use alternative Overpass mirrors:
```go
a.overpassURL = "https://overpass.kumi.systems/api/interpreter"
```

3. Implement caching to reduce requests

### Issue 3: No Water Bodies Found

**Possible reasons**:
- Location is genuinely far from water bodies (desert, mountains)
- Search radius too small
- Overpass API temporary issue

**Solutions**:
- Increase radius: `a.realFetch(ctx, lat, lon, 20.0)` (20km)
- Check OSM website to verify water bodies exist: https://www.openstreetmap.org

### Issue 4: Mock Data Still Appearing

**Check**:
```bash
# Verify environment variable is set
echo $USE_REAL_APIS

# Should output: true
```

**If not set**:
```bash
export USE_REAL_APIS=true
```

---

## Production Deployment

### 1. Add Caching Layer

```go
// Use Redis for caching
import "github.com/go-redis/redis/v8"

type CachedWaterBodyAdapter struct {
    adapter *WaterBodyAdapter
    redis   *redis.Client
}

func (c *CachedWaterBodyAdapter) FetchNearbyWaterBodies(ctx context.Context, lat, lon float64) {
    // Round to grid (0.1° = ~11km)
    gridLat := math.Round(lat*10) / 10
    gridLon := math.Round(lon*10) / 10
    
    cacheKey := fmt.Sprintf("waterbodies:%f:%f", gridLat, gridLon)
    
    // Try cache first
    if cached, err := c.redis.Get(ctx, cacheKey).Result(); err == nil {
        return parseWaterBodies(cached), nil
    }
    
    // Fetch fresh
    waterBodies, err := c.adapter.FetchNearbyWaterBodies(ctx, lat, lon)
    
    // Cache for 7 days (water bodies don't change often)
    c.redis.Set(ctx, cacheKey, serialize(waterBodies), 7*24*time.Hour)
    
    return waterBodies, err
}
```

### 2. Rate Limiting

```go
import "golang.org/x/time/rate"

type RateLimitedAdapter struct {
    adapter *WaterBodyAdapter
    limiter *rate.Limiter
}

func NewRateLimitedAdapter(adapter *WaterBodyAdapter) *RateLimitedAdapter {
    return &RateLimitedAdapter{
        adapter: adapter,
        limiter: rate.NewLimiter(rate.Every(500*time.Millisecond), 1), // 2 req/sec
    }
}

func (r *RateLimitedAdapter) FetchNearbyWaterBodies(ctx context.Context, lat, lon float64) {
    // Wait for rate limit
    r.limiter.Wait(ctx)
    
    return r.adapter.FetchNearbyWaterBodies(ctx, lat, lon)
}
```

### 3. Monitoring

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    apiCalls = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "waterbody_api_calls_total",
        },
        []string{"status"},
    )
    
    apiDuration = prometheus.NewHistogram(
        prometheus.HistogramOpts{
            Name: "waterbody_api_duration_seconds",
        },
    )
)

func (a *WaterBodyAdapter) FetchNearbyWaterBodies(ctx context.Context, lat, lon float64) {
    start := time.Now()
    
    waterBodies, err := a.realFetch(ctx, lat, lon, 10.0)
    
    apiDuration.Observe(time.Since(start).Seconds())
    
    if err != nil {
        apiCalls.WithLabelValues("error").Inc()
    } else {
        apiCalls.WithLabelValues("success").Inc()
    }
    
    return waterBodies, err
}
```

---

## Cost Analysis (Free Tier Limits)

| Service | Free Limit | Cost if Exceeded |
|---------|------------|------------------|
| GeoNames | 20,000/day | $0.50 per 1000 extra requests |
| Overpass | Unlimited* | Free (community) |

*Rate limited to 2 req/sec

**Caching recommendations**:
- With caching: Support 100K+ daily users on free tier
- Without caching: ~20K requests/day (GeoNames limit)

---

## Next Steps

1. **Test with real coordinates** in your region
2. **Implement caching** for production
3. **Add error handling** for API failures
4. **Monitor API usage** in GeoNames dashboard
5. **Consider premium GeoNames** for high-traffic apps

---

**You now have real geospatial data integration! 🌍**

Try coordinates near rivers in your city and see actual water body names appear!