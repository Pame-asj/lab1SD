.PHONY: docker-hokage docker-anbu docker-akatsuki docker-equiposninja

docker-hokage:
	docker compose run hokage

docker-anbu:
	docker compose run anbu

docker-akatsuki:
	docker compose run akatsuki

docker-equiposninja:
	docker compose run equipos