# CRUD de usuarios en Go

Este proyecto es una API HTTP pequeña para crear, consultar, actualizar y eliminar usuarios. Guarda los datos únicamente en memoria: si se detiene el programa, toda la información desaparece.

No usa paquetes externos ni una base de datos. El único código ejecutable está en `main.go`.

---

## Relación rápida entre Go y TypeScript

| Concepto | Go | TypeScript |
|---|---|---|
| Paquete de un archivo | `package main` | No existe exactamente; un módulo puede no tener archivo principal |
| Importar paquetes | `import (...)` | `import ... from "..."` |
| Clase | No hay clases | `class` |
| Método asociado a un tipo | `func (s *MemoryUserStore) Create(...)` | Métodos dentro de una clase o funciones que reciben `this` |
| Interfaz | `type UserStore interface {...}` | `interface UserStore {...}` |
| Unión implícita de tipos | `any` | `unknown` o `any` |
| Propiedad opcional | `*string` más `json:"name,omitempty"` | `name?: string` |
| Generics | Tipos paramétricos como `[]User` | `Array<User>` o `User[]` |
| Error | Valor devuelto de tipo `error` | Normalmente una excepción lanzada con `throw` |
| Ejecución principal | `func main()` | Generalmente `main()` si se define manualmente |
| Conciencia de concurrencia | `sync.RWMutex` | Promesas/eventos; Go usa concurrencia con goroutines |

Una diferencia fundamental: en Go, `error` no es una excepción. Una función puede devolver su resultado y un `error`, y la función que llama debe decidir qué hacer con él.

---

## Requisitos y ejecución

Desde PowerShell, dentro de `C:\www\crud-go`:

```powershell
go run .
```

El servidor imprimirá algo parecido a:

```text
Servidor Go escuchando en http://localhost:8080
```

El programa se mantiene ejecutándose porque `http.ListenAndServe` abre el servidor y espera peticiones. Para detenerlo, presiona `Ctrl+C`.

También puedes compilarlo:

```powershell
go build .
```

Esto produce un ejecutable llamado `crud-go.exe` en Windows.

---

# Archivo `main.go`: explicación completa

## 1. Identidad del programa

```go
package main
```

Todo archivo Go comienza con una declaración `package`. Un paquete agrupa código relacionado.

- `main` identifica al paquete de arranque de un programa ejecutable.
- Solo se necesita exactamente una función `main()` en el programa ejecutable.
- Los archivos ejecutables no se llaman automáticamente `main.go`; el nombre es una convención común.

En TypeScript esto se parece a un módulo, pero es diferente: aquí el paquete participa directamente en cómo Go compila y ejecuta el proyecto.

```go
import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
)
```

`import` carga paquetes estándar de Go. Las comillas indican nombres de paquetes; no se está importando una ruta de archivo.

- `encoding/json`: convierte entre JSON y tipos Go.
- `errors`: permite crear errores y compararlos o examinarlos con `errors.Is`.
- `fmt`: contiene funciones de formato, como `fmt.Sprintf`.
- `log`: imprime mensajes del servidor y puede terminarlo con `log.Fatal`.
- `net/http`: implementa servidor y cliente HTTP.
- `sync`: proporciona mecanismos de sincronización para acceder a memoria compartida desde varias operaciones concurrentes.

Los imports tienen que usarse. Go rechaza imports que no sean necesarios.

---

## 2. Paquete `main`, modelos y nombres exportados

### Modelos

```go
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
```

`type User struct` declara un tipo llamado `User` formado por campos.

- `ID`, `Name` y `Email` son los nombres Go de los campos.
- `string` significa texto.
- Cada campo comienza con mayúscula, por eso es exportado: puede ser usado por otros paquetes.
- En este archivo no hay otro paquete, pero estas reglas existen y conviene aprenderlas.
- Las etiquetas `` `json:"id"` `` indican el nombre JSON. Sin esa etiqueta, Go usaría `"ID"` en lugar de `"id"`.

Equivalente conceptual en TypeScript:

```ts
interface User {
  id: string;
  name: string;
  email: string;
}
```

Importante: `interface` no crea datos en TypeScript. Un `struct` en Go sí representa datos concretos almacenados en memoria.

---

```go
type CreateUserDTO struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
```

DTO significa *Data Transfer Object*: estructura usada específicamente para transportar datos entre una capa y otra.

`CreateUserDTO` contiene solo `Name` y `Email`, no `ID`. El servidor genera el ID; el cliente no debe enviarlo al crear.

Si faltan ambos campos o tienen texto vacío, el método `Create` devolverá un error. La decisión no se implementa con una etiqueta JSON, sino en código Go.

```go
type UpdateUserDTO struct {
	Name  *string `json:"name,omitempty"`
	Email *string `json:"email,omitempty"`
}
```

Aquí `*string` significa puntero a un texto, no una cadena normal.

- `nil` significa que no hay puntero/valor.
- Si no se recibe `"name"`, el campo es `nil`.
- Si se recibe `"name": "Ana"`, `dto.Name` apunta a `"Ana"`.
- Si se recibe `"name": null`, JSON lo decodifica como `nil` igual que si faltara.
- La etiqueta `omitempty` se usa al codificar: si el puntero es `nil`, no incluye el campo.

Este diseño permite actualizar solo lo enviado:

```json
{"name":"Ana"}
```

En una estructura normal `string`, una propiedad ausente se convertiría en `""` y podría confundirse con una cadena vacía enviada deliberadamente. El puntero permite distinguir “ausente” de “presente con una cadena”.

No puede distinguirse aquí entre ausencia y `null`, porque ambos terminan en `nil`.

---

### Errores conocidos

```go
var (
	ErrUserNotFound = errors.New("Usuario no encontrado")
	ErrInvalidInput = errors.New("Datos inválidos")
)
```

`var (...)` declara variables dentro de un bloque.

`errors.New` crea un nuevo valor de error que contiene un mensaje. Por convención, las variables globales de error comienzan con `Err`.

Los errores se reutilizan para que un handler pueda reconocer el problema:

- `ErrUserNotFound`: no existe ese ID.
- `ErrInvalidInput`: los datos no cumplen una regla.

En TypeScript sería posible definir excepciones como `UserNotFoundError` y `InvalidInputError`, pero aquí se usan valores `error` y `errors.Is`.

---

## 3. Contrato del almacén

```go
type UserStore interface {
	Create(dto CreateUserDTO) (User, error)
	GetAll() []User
	GetByID(id string) (User, error)
	Update(id string, dto UpdateUserDTO) (User, error)
	Delete(id string) error
}
```

Una `interface` declara qué métodos debe tener un tipo. No declara implementaciones.

Por ejemplo:

- `Create` recibe un DTO y puede devolver un `User` y un `error`.
- `GetAll` devuelve `[]User`, una porción/slice de usuarios.
- `GetByID` devuelve un usuario o un error.
- `Update` devuelve el usuario actualizado o un error.
- `Delete` devuelve solamente un error.

Esta interfaz es el puerto de acceso al almacén. El handler no conoce si los usuarios se guardan en memoria, en PostgreSQL, MongoDB o cualquier otro sistema. Solo conoce `UserStore`.

El tipo se asocia de manera implícita: no existe `implements UserStore` ni una palabra equivalente. Si `MemoryUserStore` posee exactamente los métodos anteriores con las firmas correctas, automáticamente satisface la interfaz.

Esta implementación en Go es una forma de sustitución de dependencias:

```text
HTTP Handler -> UserStore -> MemoryUserStore
```

---

## 4. Implementación en memoria

```go
type MemoryUserStore struct {
	mu     sync.RWMutex
	users  map[string]User
	nextID int
}
```

`MemoryUserStore` es la implementación concreta que guarda usuarios.

- `mu`: un `RWMutex`, o mutex de lectura/escritura.
- `users`: un mapa cuya clave es `string` y cuyo valor es `User`.
- `nextID`: el próximo número que se convertirá en ID.

Un mapa es similar a un objeto o `Map` de TypeScript. Ejemplo conceptual:

```go
map[string]User{
	"1": {ID: "1", Name: "Ana", Email: "ana@example.com"},
}
```

Un mapa no garantiza un orden estable. Por eso `GetAll` puede devolver los usuarios en distinto orden.

`sync.RWMutex` evita que varias solicitudes toquen el mapa al mismo tiempo. Sin esa protección, una escritura concurrente podría causar resultados incorrectos o pánico.

---

```go
func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{
		users:  make(map[string]User),
		nextID: 1,
	}
}
```

`func` declara una función.

- `NewMemoryUserStore` es el nombre.
- `()` indica que no recibe argumentos.
- `*MemoryUserStore` indica que devuelve un puntero al almacén.
- `&MemoryUserStore{...}` crea una instancia y devuelve su dirección.
- `make(map[string]User)` inicializa el mapa. Un mapa sin inicializar con `nil` no puede recibir datos.
- `nextID: 1` comienza los IDs en `1`.

En Go no hay constructores llamados `constructor`. Por convención, `NewTipo` funciona como constructor.

No confundir:

- `MemoryUserStore{}` crea un valor.
- `&MemoryUserStore{}` crea un valor y entrega un puntero.
- `*MemoryUserStore` es el tipo de ese puntero.

---

### Crear usuario

```go
func (s *MemoryUserStore) Create(dto CreateUserDTO) (User, error) {
```

Esta declaración contiene un receptor:

```go
(s *MemoryUserStore)
```

`s` es similar a `this` en TypeScript, pero requiere ser nombrado explícitamente. Permite que el método acceda a `s.users`, `s.mu` y `s.nextID`.

`Create(dto CreateUserDTO)` recibe un DTO.

`(User, error)` significa que se devuelven dos valores.

---

```go
	if dto.Name == "" || dto.Email == "" {
		return User{}, ErrInvalidInput
	}
```

`if` ejecuta el bloque si la condición es verdadera.

`==` compara igualdad. `||` significa “o”.

Si falta el nombre o el email:

- `return User{}` devuelve un usuario vacío.
- `ErrInvalidInput` devuelve el error conocido.

No se lanza una excepción. La devolución es una pareja de valores.

---

```go
	s.mu.Lock()
	defer s.mu.Unlock()
```

`Lock()` bloquea el almacén para escritura. Durante ese bloqueo, ninguna otra operación puede adquirir acceso de escritura o lectura compatible.

`defer` significa “ejecuta esta llamada justo antes de que la función termine”. Esto incluye una salida por `return`.

Entonces `defer s.mu.Unlock()` garantiza que el bloqueador se libere si:

- se completa correctamente;
- ocurre un `return` anticipado;
- aparece otro control de salida.

Es una forma segura de evitar olvidar `Unlock()`.

---

```go
	id := fmt.Sprintf("%d", s.nextID)
	s.nextID++
```

`:=` declara una variable nueva y le asigna su tipo automáticamente.

`fmt.Sprintf("%d", s.nextID)` convierte el entero `nextID` a texto decimal:

- `nextID = 1` produce `"1"`.
- `nextID = 2` produce `"2"`.
- `%d` indica que se espera un número entero.

`++` incrementa `s.nextID` en uno. Es una instrucción válida en Go, pero no puedes escribir `s.nextID = s.nextID++`.

---

```go
	user := User{
		ID:    id,
		Name:  dto.Name,
		Email: dto.Email,
	}
	s.users[id] = user
	return user, nil
```

`user := User{...}` crea un nuevo usuario.

Dentro del mapa:

```go
s.users[id] = user
```

crea o reemplaza la entrada cuya clave es `id`.

`return user, nil` devuelve:

- el usuario como primer resultado;
- `nil` como segundo resultado, indicando que no hubo error.

`nil` no es cero universal ni `null` exactamente; significa ausencia de valor para referencias/punteros y varios tipos relacionados.

---

### Obtener todos los usuarios

```go
func (s *MemoryUserStore) GetAll() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}
```

`[]User` es un slice: una secuencia dinámica de valores `User`.

Aunque se parece a un arreglo de TypeScript, no es exactamente el mismo tipo. Un slice contiene además longitud y capacidad, y puede crecer mediante `append`.

`RLock()` permite lecturas simultáneas por varias operaciones. Si una operación solicitó `Lock()` para escribir, las lecturas esperan.

`make([]User, 0, len(s.users))` crea un slice:

- longitud inicial `0`;
- capacidad inicial `len(s.users)`;
- capacidad preasignada para evitar varias reasignaciones internas.

`len(s.users)` devuelve la cantidad de elementos del mapa.

`range s.users` recorre el mapa.

```go
for _, u := range s.users
```

En cada iteración:

- el primer valor sería la clave;
- `_` indica que se desprecia la clave;
- `u` contiene el valor `User`.

`append(result, u)` agrega `u` al final del slice y puede devolver un nuevo slice si se modifica su capacidad. La asignación `result = append(...)` almacena ese resultado.

El mapa puede cambiar durante otras operaciones solo si se rompe el bloqueo; el bloqueo evita eso mientras `GetAll` copia los usuarios.

---

### Obtener un usuario por ID

```go
func (s *MemoryUserStore) GetByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return User{}, ErrUserNotFound
	}
	return user, nil
}
```

`:=` recibe dos valores del mapa:

- `user`: el usuario asociado a la clave, o el valor cero si no existe;
- `exists`: `true` si la clave existió.

`!exists` niega el booleano.

Si no existe, se devuelve un usuario vacío y `ErrUserNotFound`.

El valor cero de `User` es:

```go
User{ID: "", Name: "", Email: ""}
```

Se usa como valor vacío compatible con la firma, no como usuario válido.

---

### Actualizar usuario

```go
func (s *MemoryUserStore) Update(id string, dto UpdateUserDTO) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return User{}, ErrUserNotFound
	}
```

Esta función usa `Lock()` porque puede modificar el mapa.

Primero obtiene una copia del usuario. En Go, `User` es un struct por valor: modificar campos locales no modifica automáticamente el mapa.

Después se valida la existencia antes de modificar nada.

---

```go
	if dto.Name != nil {
		if *dto.Name == "" {
			return User{}, ErrInvalidInput
		}
		user.Name = *dto.Name
	}
```

`dto.Name != nil` significa que el cliente incluyó ese campo o envió un texto distinto de `null`.

`*dto.Name` desreferencia el puntero y obtiene el texto real.

Si es `""`, se rechaza la actualización.

Si es válido, `user.Name = *dto.Name` copia el texto al campo local.

Si `dto.Name == nil`, no se hace nada y el nombre anterior permanece.

El mismo patrón se aplica al email:

```go
	if dto.Email != nil {
		if *dto.Email == "" {
			return User{}, ErrInvalidInput
		}
		user.Email = *dto.Email
	}
```

---

```go
	s.users[id] = user
	return user, nil
```

Luego de aplicar todos los cambios al struct local, se vuelve a asignar al mapa. Sin esta última asignación, el usuario no cambiaría.

Si `Name` era válido pero `Email` era vacío, la función devuelve un error antes de asignar al mapa. Por esta razón, el nombre no queda actualizado parcialmente.

---

### Eliminar usuario

```go
func (s *MemoryUserStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return ErrUserNotFound
	}
	delete(s.users, id)
	return nil
}
```

`Delete` recibe el ID y solo devuelve `error`.

`if _, exists := s.users[id]; !exists` usa dos variables:

- `_` descarta el posible valor encontrado;
- `exists` indica si existía la clave.

`delete(s.users, id)` elimina la entrada del mapa.

`return nil` indica eliminación exitosa.

El bloque completo usa el bloqueador de escritura porque modifica el mapa.

---

## 5. Capa HTTP

```go
type UserHandler struct {
	store UserStore
}
```

`UserHandler` contiene un campo llamado `store` cuyo tipo es la interfaz `UserStore`.

Al definirlo como interfaz y no como `*MemoryUserStore`, el handler puede trabajar con otras implementaciones sin cambiar su código.

```go
func NewUserHandler(store UserStore) *UserHandler {
	return &UserHandler{store: store}
}
```

`NewUserHandler` recibe cualquier tipo que satisfaga `UserStore` y devuelve un puntero a `UserHandler`.

`&UserHandler{store: store}` crea el handler y asigna el almacén recibido al campo.

Es común abreviar el último `store` como variable y campo; en Go las palabras representan lugares distintos según el contexto:

- el argumento `store` es el parámetro;
- `store: store` usa ese valor para inicializar el campo `store`.

---

### Escribir respuestas JSON

```go
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}
```

`http.ResponseWriter` representa la respuesta que se enviará al cliente.

`status int` es el código HTTP, como `200`, `201` o `404`.

`payload any` puede recibir cualquier tipo. `any` es un alias de `interface{}`. Significa “un valor de algún tipo conocido en tiempo de ejecución”.

`w.Header().Set(...)` agrega una cabecera HTTP.

`Content-Type: application/json` indica al cliente que el cuerpo está en JSON.

`w.WriteHeader(status)` escribe el código de estado.

Después:

```go
json.NewEncoder(w).Encode(payload)
```

crea un encoder que escribe directamente en la respuesta HTTP y convierte `payload` a JSON.

`_ =` descarta el posible `error` devuelto por `Encode`. Este programa no registra ese tipo de error. Para una aplicación de producción, podría registrarse o gestionarse.

`if payload != nil` evita escribir un cuerpo JSON en respuestas como `204 No Content`.

---

### Escribir errores

```go
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
```

`map[string]string` crea un objeto con claves y valores de texto.

En JSON se convierte a algo como:

```json
{"error":"Usuario no encontrado"}
```

Esta función evita repetir la construcción de respuestas de error en cada handler.

---

### Crear usuario por HTTP

```go
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var dto CreateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "JSON mal formado")
		return
	}
```

`CreateUser` es un handler HTTP. Un handler normalmente recibe:

- `w`: dónde escribir la respuesta;
- `r`: la petición recibida.

`var dto CreateUserDTO` crea una variable con el valor cero del DTO:

```text
Name: "", Email: ""
```

`json.NewDecoder(r.Body).Decode(&dto)` lee el cuerpo de la petición y lo decodifica.

`&dto` entrega la dirección del DTO para que JSON pueda modificar sus campos.

`if err := ...; err != nil` tiene alcance limitado: `err` solo existe dentro del `if` y sus bloques asociados.

`http.StatusBadRequest` es una constante HTTP cuyo valor es `400`.

`return` termina el handler sin continuar hacia el almacén.

---

```go
	user, err := h.store.Create(dto)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "name y email son obligatorios")
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}
```

`h.store.Create(dto)` llama al almacén mediante la interfaz.

`:=` declara `user` y `err` porque ambas variables son nuevas en ese ámbito.

`err != nil` significa que ocurrió un error.

`errors.Is(err, ErrInvalidInput)` intenta determinar si `err` representa o envuelve el error conocido. Es preferible a una comparación textual como `err.Error() == "Datos inválidos"`.

Una coincidencia produce `400 Bad Request`.

Los errores desconocidos producen `500 Internal Server Error`.

Si todo sale bien, `http.StatusCreated` usa el código `201` y envía el usuario creado como JSON.

---

### Obtener todos

```go
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.store.GetAll()
	writeJSON(w, http.StatusOK, users)
}
```

El parámetro `r` no se usa. Esto es válido en Go: los parámetros pueden quedar sin usar.

`GetAll` devuelve el slice.

`http.StatusOK` vale `200`.

Si no hay usuarios, `GetAll` crea un slice vacío con longitud cero. Por eso el JSON esperado es `[]`, no `null`.

---

### Obtener por ID

```go
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := h.store.GetByID(id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	writeJSON(w, http.StatusOK, user)
}
```

`r.PathValue("id")` obtiene el segmento nombrado `{id}` del patrón de ruta registrado en el servidor.

En una petición a `/users/5`, `id` será `"5"`.

Si el almacén devuelve `ErrUserNotFound`, se responde `404 Not Found`. `err.Error()` convierte el error en texto:

```text
Usuario no encontrado
```

Cualquier otro error produce `500`.

Si no hay error, se responde `200` con el usuario.

---

### Actualizar por HTTP

```go
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var dto UpdateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "JSON mal formado")
		return
	}
```

Primero extrae el ID de la ruta.

Luego crea un `UpdateUserDTO` e intenta decodificar el cuerpo JSON.

Los punteros permiten que los campos ausentes sean `nil`.

---

```go
	user, err := h.store.Update(id, dto)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "error interno")
		}
		return
	}

	writeJSON(w, http.StatusOK, user)
}
```

`switch` selecciona el primer caso verdadero. Al no indicar una expresión después de `switch`, cada `case` contiene su propia condición.

- usuario no encontrado: `404`;
- datos inválidos: `400`;
- cualquier otro error: `500`.

El `return` impide escribir una respuesta exitosa después de haber escrito un error.

Si termina bien, responde `200` y el usuario actualizado.

---

### Eliminar por HTTP

```go
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.Delete(id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
```

Extrae el ID y llama a `Delete`.

Al igual que en los otros handlers, se transforma el error de dominio en un estado HTTP.

`204 No Content` significa éxito sin cuerpo de respuesta.

No se llama a `writeJSON` porque la respuesta debe estar vacía.

---

## 6. Registro de rutas y arranque

```go
func main() {
	store := NewMemoryUserStore()
	handler := NewUserHandler(store)
```

`main` es la función que ejecuta el programa.

Primero crea el almacén concreto.

Luego crea el handler y le entrega la interfaz `UserStore`. Como `*MemoryUserStore` implementa todos los métodos requeridos, puede pasarse al constructor.

---

```go
	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", handler.CreateUser)
	mux.HandleFunc("GET /users", handler.GetUsers)
	mux.HandleFunc("GET /users/{id}", handler.GetUserByID)
	mux.HandleFunc("PATCH /users/{id}", handler.UpdateUser)
	mux.HandleFunc("DELETE /users/{id}", handler.DeleteUser)
```

`NewServeMux` crea un multiplexor/ruteador HTTP.

Cada `HandleFunc` registra:

1. un método HTTP;
2. un patrón de ruta;
3. la función que recibe la petición.

Los patrones incluyen método y ruta:

- `POST /users`: crea.
- `GET /users`: consulta todos.
- `GET /users/{id}`: consulta uno.
- `PATCH /users/{id}`: actualiza parcialmente.
- `DELETE /users/{id}`: elimina.

`{id}` es una variable de ruta. Go la hace disponible mediante `r.PathValue("id")`.

Esta sintaxis moderna de rutas no debe confundirse con frameworks como Express. El servidor HTTP estándar ya incluye esta capacidad.

Ejemplos:

```text
POST   /users       llama a CreateUser
GET    /users       llama a GetUsers
GET    /users/3     llama a GetUserByID con id="3"
PATCH  /users/3     llama a UpdateUser con id="3"
DELETE /users/3     llama a DeleteUser con id="3"
```

---

```go
	addr := ":8080"
	log.Printf("Servidor Go escuchando en http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
```

`":8080"` significa escuchar en el puerto `8080` de todas las interfaces disponibles.

`log.Printf` imprime un mensaje con formato.

`%s` se reemplaza por `addr`, produciendo:

```text
http://localhost:8080
```

`\n` indica una nueva línea.

`http.ListenAndServe(":8080", mux)`:

- abre el puerto;
- utiliza `mux` para encontrar el handler correspondiente;
- bloquea la ejecución mientras espera peticiones.

Si falla al iniciar el servidor, devuelve un `error`.

`if err := ...; err != nil` comprueba ese error.

`log.Fatal(err)` imprime el error y termina el proceso.

---

# Flujo completo de una petición

Ejemplo: `POST /users` con este cuerpo:

```json
{
  "name": "Ana",
  "email": "ana@example.com"
}
```

El recorrido es:

```text
Cliente HTTP
    |
    v
ServeMux reconoce POST /users
    |
    v
UserHandler.CreateUser
    |
    v
JSON Decoder -> CreateUserDTO
    |
    v
UserStore.Create(dto)
    |
    v
MemoryUserStore valida y usa su mutex
    |
    v
Se crea el ID y se guarda en el mapa
    |
    v
Se devuelve (User, nil)
    |
    v
CreateUser usa writeJSON
    |
    v
HTTP 201 + JSON
```

---

# Ejemplos para probar

## Crear

```powershell
curl.exe -X POST http://localhost:8080/users `
  -H "Content-Type: application/json" `
  -d '{\"name\":\"Ana\",\"email\":\"ana@example.com\"}'
```

Respuesta típica:

```json
{"id":"1","name":"Ana","email":"ana@example.com"}
```

## Obtener todos

```powershell
curl.exe http://localhost:8080/users
```

## Obtener uno

```powershell
curl.exe http://localhost:8080/users/1
```

## Actualizar parcialmente

```powershell
curl.exe -X PATCH http://localhost:8080/users/1 `
  -H "Content-Type: application/json" `
  -d '{\"name\":\"Ana María\"}'
```

También se puede actualizar solo el email:

```powershell
curl.exe -X PATCH http://localhost:8080/users/1 `
  -H "Content-Type: application/json" `
  -d '{\"email\":\"nuevo@example.com\"}'
```

## Eliminar

```powershell
curl.exe -X DELETE http://localhost:8080/users/1
```

Con PowerShell, `curl.exe` evita que `curl` sea interpretado como alias de PowerShell.

---

# Conceptos importantes para aprender

## Valores y punteros

Go tiene valores y punteros.

- `User` es un valor.
- `*User` es un puntero a un valor.
- `&user` obtiene la dirección de `user`.
- `*pointer` obtiene el valor apuntado.

Ejemplo:

```go
user := User{Name: "Ana"} // valor
pointer := &user          // *User
user2 := *pointer         // copia el User apuntado
```

Cambiar `pointer.Name = "Luis"` también cambiaría `user`, porque apuntan a la misma ubicación.

En Go, el receptor en los métodos usa punteros cuando necesita modificar o compartir el estado:

```go
func (s *MemoryUserStore) Create(...)
```

Sin el `*`, el método recibiría una copia de `MemoryUserStore`, y cada llamada usaría otra copia de los campos.

---

## Slice, arreglo y mapa

| Tipo | Ejemplo | Uso |
|---|---|---|
| Arreglo | `[3]int` | longitud fija |
| Slice | `[]int` | longitud variable |
| Mapa | `map[string]int` | claves y valores |

Ejemplo:

```go
numbers := []int{10, 20, 30}
numbers = append(numbers, 40)

ages := map[string]int{}
ages["Ana"] = 25
```

---

## Exportación

En Go:

- un nombre iniciado con mayúscula se exporta: `User`, `CreateUser`, `NewMemoryUserStore`;
- un nombre iniciado con minúscula permanece en el paquete: `nextID`, `writeJSON`.

Esto no es exactamente `public` y `private`; es una regla de visibilidad entre paquetes.

---

## Valores cero

Cuando declaras una variable sin asignarle valor, Go le entrega un valor cero definido:

| Tipo | Valor cero |
|---|---|
| `string` | `""` |
| `int` | `0` |
| `bool` | `false` |
| puntero | `nil` |
| slice | `nil` |
| mapa | `nil` |
| `struct` | todos sus campos reciben sus valores cero |

Por eso `var dto CreateUserDTO` ya crea campos vacíos válidos.

---

## Errores

La forma Go habitual es:

```go
resultado, err := hacerAlgo()
if err != nil {
	// manejar el error
}
```

No se reemplaza siempre con `try/catch`.

`errors.Is` ayuda a reconocer un error conocido, incluso si el código lo envuelve o lo conserva a través de operaciones adicionales.

---

## Concurrencia y mutex

Go puede atender varias peticiones concurrentemente.

El mapa no es seguro ante escritura concurrente por sí mismo. Si dos solicitudes crean usuarios al mismo tiempo, ambas podrían tocarlo sin coordinación.

Este proyecto usa `RWMutex`:

- `RLock`/`RUnlock`: operaciones de lectura;
- `Lock`/`Unlock`: operaciones de escritura;
- `defer` garantiza que la liberación suceda al salir.

Esto mantiene las operaciones coordinadas sin que dos actualizaciones modifiquen internamente el estado de forma impredecible.

---

# Limitaciones actuales

1. Los datos viven en memoria y se pierden al reiniciar.
2. No hay persistencia en archivos o base de datos.
3. No hay validación de formato de email.
4. No hay autenticación.
5. `GetAll` no garantiza un orden concreto porque recorre un mapa.
6. No valida que campos JSON desconocidos sean rechazados.
7. No registra errores al fallar `json.Encoder`.

Estas limitaciones no impiden usar el proyecto como ejemplo didáctico. Para bases de datos, validaciones y autenticación se introducirían nuevas capas sin necesariamente cambiar los handlers.
