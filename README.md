# Sistema de Gestión Bibliotecaria Backend

Este proyecto consiste en el desarrollo de un componente de servidor (Backend) altamente eficiente para la gestión automatizada de catálogos de libros, administración de usuarios y procesamiento de transacciones de préstamos. El sistema expone una arquitectura orientada a servicios mediante una API REST desarrollada de forma nativa en Go (Golang).

## Stack Tecnológico Utilizado

* Lenguaje de Programación: Go (Golang)
* Gestor de Base de Datos: MariaDB (Administrado mediante DBeaver)
* Mapeador del Modelo Relacional: GORM (Object-Relational Mapping para Go)
* Protocolo de Comunicación: HTTP (Manejo de Payloads en formato estandarizado JSON)

## Arquitectura y Componentes Clave

El backend ha sido estructurado siguiendo principios rigurosos de ingeniería de software, aplicando de manera transversal los pilares de la programación orientada a objetos, abstracción y concurrencia avanzada:

* Abstracción mediante Interfaces (Inversión de Dependencias): Se implementaron los contratos puros UserOperations y CatalogOperations en la capa de persistencia (package repository). Esto aísla por completo las reglas del servidor HTTP del almacenamiento físico de los datos.
* Procesamiento Funcional Genérico: Diseño de funciones de orden superior (Filter y Reduce implementando tipos genéricos de Go en el package fp). Esto permite auditar y transformar colecciones de datos en memoria de manera inmutable sin alterar los registros físicos primarios.
* Orquestación Concurrente de Alta Disponibilidad: Simulación y manejo asíncrono de solicitudes simultáneas en la ruta de préstamos mediante el uso coordinado de Goroutines y mecanismos de sincronización controlada con sync.WaitGroup, optimizando el uso de la CPU ante ráfagas de transacciones en paralelo.

## Estructura del Proyecto

```text
gestion-libros/
├── domain/        # Definición de estructuras núcleo de datos (Book, User)
├── repository/    # Definición de contratos e interfaces de almacenamiento
├── fp/            # Funciones de orden superior (Filter y Reduce genéricos)
├── main.go        # Servidor principal, configuración de enrutamiento HTTP y controladores
├── go.mod         # Gestión de dependencias del módulo
└── go.sum         # Verificación y firmas de las dependencias
