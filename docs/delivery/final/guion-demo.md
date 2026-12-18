# Guion de demostración (2–3 minutos)

> No se ha grabado ningún vídeo. Este guion sirve para grabarlo o para hacer la demostración en directo con los servicios locales en marcha (ver [`instalacion.md`](instalacion.md)).

**Preparación:**

- Navegador a 1280 px, en `http://localhost:<WEB_PORT>`.
- Una segunda pestaña ya en `/admin/login`.
- Credenciales del `.env` a mano, sin mostrarlas en pantalla.

| Tiempo | Pantalla | Qué hacer y decir |
|---|---|---|
| 0:00–0:20 | Home `/` | "Descubre Barquisimeto, agencia digital de turismo de la Ciudad de los Crepúsculos". Señalar la foto auténtica de la Catedral con su crédito y la licencia CC BY-SA |
| 0:20–0:55 | `/atractivos` (HU-001) | Escribir "obelisco" y buscar; quitar la búsqueda y pulsar la categoría "Histórico". Mostrar que la URL refleja los filtros, la paginación y el crédito de cada foto. Mencionar los estados de vacío y error |
| 0:55–1:35 | `/alojamientos` → Solicitar reserva (HU-002) | Elegir "Posada Cardenalito Demo". Enviar con la salida anterior a la entrada: aparece el error de la API en el campo. Corregir y enviar: "Solicitud recibida" con referencia y estado `PENDING`. Aclarar que no confirma disponibilidad ni genera pagos |
| 1:35–2:30 | `/admin/login` → `/admin/solicitudes` (HU-003) | Iniciar sesión. La solicitud recién creada aparece la primera entre las pendientes. Abrir "Contacto y observaciones" y pulsar **Confirmar**: aparece el aviso y la solicitud sale de pendientes. Filtrar por "Confirmadas": está ahí, sin botones. Mencionar que un segundo administrador recibiría un `409` con el estado real |
| 2:30–2:50 | Panel | Pulsar **Cerrar sesión**. Volver a `/admin/solicitudes`: redirige al login |
| 2:50–3:00 | Cierre | "Go/Chi, PostgreSQL, Next.js 16; JWT en cookie HttpOnly; 22 unitarias y 30 de integración en verde; 25 E2E, 24 de ellas sin la instancia con la API caída" |
