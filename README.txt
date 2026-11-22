How to run:
    docker compose up -d --build datasmith
add ssh passkey:
    docker volume inspect datasmith_ssh_keys
    echo "KEY" | sudo tee -a PATH 
inspect database:
    tables: chats, messages, projects, users
    SELECT * FROM {TABLE}
    rm -f ./data/chats.db*
