.PHONY: help deploy demo destroy test

help:
	@echo "Cibles disponibles : deploy, demo, destroy, test"

deploy:
	@echo "A implementer (R1) : deploiement complet de la flotte"

demo:
	@echo "A implementer (R5) : scenario de demonstration"

destroy:
	@echo "A implementer (R1) : suppression de l'environnement"

test:
	@echo "A implementer (R2) : tests unitaires et tests de temps"
