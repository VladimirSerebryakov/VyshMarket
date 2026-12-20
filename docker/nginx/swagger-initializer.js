window.addEventListener("load", () => {
  SwaggerUIBundle({
    dom_id: "#swagger-ui",
    url: "/api/swagger.yaml",
    deepLinking: true,
    validatorUrl: null,
  });
});
