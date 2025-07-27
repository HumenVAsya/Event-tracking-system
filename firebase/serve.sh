#!/bin/bash
# serve.sh
# Start only the Firestore emulator

# Create firebase.json if it doesn't exist
if [ ! -f firebase.json ]; then
    cat > firebase.json << EOF
{
  "emulators": {
    "firestore": {
      "host": "0.0.0.0",
      "port": 8080
    }
  }
}
EOF
fi

# Start the Firestore emulator
firebase emulators:start --only firestore --project $FIREBASE_PROJECT