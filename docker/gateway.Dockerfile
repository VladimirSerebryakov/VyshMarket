FROM swaggerapi/swagger-ui:v5.31.0 AS swagger

FROM nginx:1.28-alpine
COPY docker/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=swagger /usr/share/nginx/html/ /usr/share/nginx/html/swagger/
COPY docker/nginx/swagger-initializer.js /usr/share/nginx/html/swagger/swagger-initializer.js
COPY api/swagger.yaml api/orders.yaml api/payments.yaml /srv/openapi/
