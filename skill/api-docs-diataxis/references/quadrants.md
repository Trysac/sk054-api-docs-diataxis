# Diataxis quadrants for API docs

| Quadrant | Reader goal | Content | Typical title |
| --- | --- | --- | --- |
| Tutorial | learn by doing | one guided path with a visible result | Getting started |
| How-to | solve a task | steps for one concrete goal | How to list users |
| Reference | look up facts | every endpoint, parameter and response | GET /users |
| Explanation | understand | concepts, design, authentication, limits | Authentication and rate limits |

## Checklist

- One quadrant per page; split pages that mix them.
- A tutorial exists and ends with a working request and its response code.
- Every endpoint of the spec has a reference entry.
- Every curl example uses a path, method and parameters declared in the spec.
- Every example shows the response code it returns.
- An explanation page covers authentication and limits.
- Every internal link resolves.
