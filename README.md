# The Docker overrides

Before deploying: build can be tested by running **docker compose up**
This will take in:

- docker-compose.yml
- .env file (not committed to github)

If everything with the build is working properly, this means that:

- the images are ready to be sent to dockerhub, so they can be easily pulled down later in at the deployment machine

# Pushing to Dockerhub

- the script **deploy.sh** is located in the folder ./scripts
- requires entering a version number - will create images
  nindgabeet/golang_server/<version> and nindgabeet/golang_server/<latest>

# Deployment Build

The deployment strategy is current simple

- Send docker-compose.yml and docker-compose-override.yml to the deployment machine
- optionally, also send the .env file over, through something like SCP
- on deployment machine: run

```
docker compose -f docker-compose.yml \
docker-compose-override.yml up


```

If there are issues, run :

```
docker compose -f docker-compose.yml \
docker-compose-override.yml config


```
