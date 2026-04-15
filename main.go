#!/usr/bin/env python3
"""
Prometheus - Metrics query tool
Query Prometheus metrics API
"""
import sys
import requests
import json
from datetime import datetime

PROM_URL = "http://localhost:9090"

def query(query_str):
    r = requests.get(f"{PROM_URL}/api/v1/query", params={"query": query_str})
    data = r.json()
    
    if data["status"] == "success":
        for result in data["data"]["result"]:
            metric = result["metric"]
            value = result["value"]
            print(f"{metric} = {value[1]}")
    else:
        print(f"Error: {data}")

def query_range(query_str, start, end, step="15s"):
    params = {"query": query_str, "start": start, "end": end, "step": step}
    r = requests.get(f"{PROM_URL}/api/v1/query_range", params=params)
    data = r.json()
    
    if data["status"] == "success":
        for result in data["data"]["result"]:
            metric = result["metric"]
            print(f"\n{metric}:")
            for timestamp, value in result["values"]:
                dt = datetime.fromtimestamp(timestamp)
                print(f"  {dt}: {value}")
    else:
        print(f"Error: {data}")

def targets():
    r = requests.get(f"{PROM_URL}/api/v1/targets")
    data = r.json()
    
    print("Active Targets:")
    for target in data["data"]["activeTargets"]:
        print(f"  {target['labels']['job']}: {target['labels']['instance']} - {target['health']}")

def alerts():
    r = requests.get(f"{PROM_URL}/api/v1/alerts")
    data = r.json()
    
    print("Alerts:")
    for alert in data["data"]["alerts"]:
        state = alert["state"]
        name = alert["labels"]["alertname"]
        print(f"  [{state}] {name}")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: prometheus <query|targets|alerts> [args...]")
        sys.exit(1)
    
    cmd = sys.argv[1]
    
    if cmd == "query" and len(sys.argv) > 2:
        query(" ".join(sys.argv[2:]))
    elif cmd == "targets":
        targets()
    elif cmd == "alerts":
        alerts()
    else:
        print("Usage: prometheus <query|targets|alerts>")
