# OpenWeightlifting Makefile
# Shortcuts to the most common tools should be implemented here.

# Federations kept in event_data but left out of the build (non-Latin names, awaiting a translation step)
EXCLUDED_FEDS := KOR SRB

# Copies event_data into the backend for embedding, minus EXCLUDED_FEDS. CI and deploy use this too.
.PHONY: copy_event_data
copy_event_data:
	mkdir -p backend/event_data
	cp -R event_data/. backend/event_data/
	rm -rf $(addprefix backend/event_data/,$(EXCLUDED_FEDS))

# Builds the backend server executable
.PHONY: build_backend
build_backend: copy_event_data
	cd backend && go build -o backend

# Builds the frontend files
.PHONY: build_frontend
build_frontend:
	@cd scripts && pipenv install && pipenv run python3 fe_builder.py
	cd frontend && npm install

.PHONY: check_db
DB ?= ""
check_db:
	@cd scripts && pipenv run python3 check_db.py $(DB)

.PHONY: generate-docs
generate-docs:
	echo "Generating docs..."
	cd backend && swag init --parseDependency --parseInternal

# Removes build files.
.PHONY: clean
clean:
	rm -f backend/backend
	rm -rf backend/event_data

# Removes build files plus cached dependencies.
.PHONY: veryclean
veryclean: clean
	rm -rf frontend/node_modules
