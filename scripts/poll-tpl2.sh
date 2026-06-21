#!/bin/bash
for i in $(seq 1 18); do
  sleep 10
  STATUS=$(cubemastercli tpl list 2>/dev/null | grep tpl- | awk '{print $2}')
  echo "Attempt $i: $STATUS"
  if [ "$STATUS" = "READY" ] || [ "$STATUS" = "SUCCESS" ]; then
    echo "Template ready!"
    cubemastercli tpl list
    break
  fi
  if [ "$STATUS" = "FAILED" ] || [ "$STATUS" = "ERROR" ]; then
    echo "Template failed!"
    cubemastercli tpl list
    break
  fi
done
