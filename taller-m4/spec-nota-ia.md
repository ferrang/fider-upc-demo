# Spec de ejemplo · Nota con IA para los votantes cuando una idea cambia de estado

Taller del M4 · Arquitectura de aplicaciones para PMs · AI-Powered Product Manager (UPC School)

> Es una spec de producto de ejemplo para el taller. No es una funcionalidad real de Fider.

## Contexto

Fider es un portal de feedback de producto. Los usuarios proponen ideas, las votan y las comentan. El equipo de producto revisa las ideas y les cambia el estado: abierta, planificada, en curso, completada, rechazada o duplicada. Al cambiar el estado, el equipo puede escribir una respuesta.

## Problema

- **Votar no suscribe.** Quien solo ha votado una idea no recibe ningún aviso cuando cambia de estado. Hoy solo reciben aviso quien escribió la idea, quien la comentó, quien se suscribió a mano y el equipo.
- **El aviso actual dice poco.** Explica que el estado ha cambiado y añade la respuesta del equipo, si la hay. A menudo el equipo cambia el estado sin escribir nada.
- **Resultado:** quien vota no sabe qué ha pasado con su idea y deja de participar en el portal.

## Hipótesis

Si quien vota recibe una nota breve y clara cada vez que su idea cambia de estado, volverá más al portal, comentará más y confiará más en que el equipo escucha.

## Propuesta

Cuando el equipo cambia el estado de una idea, Fider escribe con IA una nota breve que explica qué significa el nuevo estado para quien la votó. La IA se basa en la idea, la respuesta del equipo y los comentarios. La nota se envía por email a quien votó y se muestra en la página de la idea.

Ejemplo de nota:

> Tu idea «Exportar informes a Excel» está **planificada**. El equipo la ha incluido en el trabajo del próximo trimestre y ha recogido la petición de mantener los filtros al exportar. Te avisaremos cuando esté en curso. *Nota escrita con IA a partir de la respuesta del equipo.*

## Alcance

**Incluye:** los estados planificada, en curso, completada y rechazada; el email a quien votó; la nota en la página de la idea.

**No incluye:** notas distintas para cada persona, traducciones, respuestas automáticas a comentarios y el estado duplicada, que ya enlaza la idea original.

## Requisitos

1. **Una nota por cambio de estado.** La misma nota sirve para todas las personas que votaron.
2. **Breve.** Dos o tres frases, unas 35 palabras como máximo, en el idioma del portal.
3. **Transparente.** La nota indica que está escrita con IA.
4. **Respeta las preferencias.** Quien ha desactivado los avisos o los emails no recibe nada.
5. **Visible en la idea.** La nota aparece en la página de la idea, debajo de la respuesta del equipo.
6. **No bloquea.** Si la IA falla o tarda, el cambio de estado y los avisos habituales salen igual, sin nota.
7. **Deseable:** el equipo puede revisar y editar la nota antes del envío.

## Restricciones

- **Rendimiento:** cambiar el estado no puede tardar más que hoy.
- **Coste:** como máximo 0,50 $ al mes por cliente en uso normal.
- **Privacidad:** no se envían emails ni otros datos de contacto al proveedor de IA.
- **Clientes separados:** Fider aloja muchos portales de clientes distintos. Cada cliente solo ve sus propias notas.

## Métricas

- Porcentaje de votantes que abren el email de la nota.
- Porcentaje de votantes que vuelven a la idea en los 7 días siguientes.
- Comentarios nuevos en la idea después del cambio de estado.
- Quejas o bajas de los avisos por email.

## Criterios de aceptación

- **Dado** que una idea con votos pasa a planificada, **cuando** el equipo guarda el cambio, **entonces** cada votante con los avisos activados recibe un email con la nota y la nota aparece en la idea.
- **Dado** que el proveedor de IA no responde, **cuando** el equipo cambia el estado, **entonces** el cambio se guarda y los avisos habituales salen sin nota.
- **Dado** que un votante ha desactivado los emails, **cuando** cambia el estado, **entonces** no recibe ningún email.
- **Dado** que dos clientes tienen ideas con el mismo número, **cuando** se genera la nota de una, **entonces** el otro cliente nunca la ve.

## Preguntas abiertas

- ¿Votar debería suscribir a la idea, o la nota es un aviso aparte para quien votó?
- ¿Qué proveedor y qué modelo de IA usamos? ¿Hace falta que los datos se queden en la UE?
- ¿La nota se genera al momento o en segundo plano?
- ¿La revisión del equipo antes del envío es obligatoria u opcional?
- ¿La funcionalidad es para todos los planes o solo para los de pago?
