from fastapi import FastAPI, HTTPException
from datetime import datetime, timezone
import httpx
import shutil
import time

app = FastAPI()

start_time = time.time()

def get_system_status():
    uptime_hours = (time.time() - start_time) / 3600

    _, _, free = shutil.disk_usage("/")
    free_mb = free // (1024 * 1024)

    timestamp = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")

    return f"{timestamp}: uptime {uptime_hours:.2f} hours, free disk in root: {free_mb} MBytes"

def write_to_vstorage(content: str):
    try:
        with open("/vstorage/logs.txt", "a") as f:
            f.write(content + "\n")
    except Exception as e:
        print(f"Error writing to vStorage: {e}")

async def send_to_storage(content: str):
    try:
        async with httpx.AsyncClient() as client:
            response = await client.post(
                "http://storage:3000/log",
                content=content,
                headers={"Content-Type": "text/plain"}
            )
            return response.status_code == 200
    except Exception as e:
        print(f"Error sending to storage: {e}")
        return False

@app.get("/status")
async def get_status():
    service1_record = get_system_status()

    write_to_vstorage(service1_record)
    await send_to_storage(service1_record)

    try:
        async with httpx.AsyncClient() as client:
            response = await client.get("http://service2:8080/status")
            service2_record = response.text

            combined_response = f"{service1_record}\n{service2_record}"
            return combined_response
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Error contacting Service2: {e}")

@app.get("/log")
async def get_log():
    try:
        async with httpx.AsyncClient() as client:
            response = await client.get("http://storage:3000/log")
            return response.text
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Error contacting Storage: {e}")

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8199)