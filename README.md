# Implementacja algorytmu wzajemnego wykluczania procesów w topologii pierścienia

Założenia:
* N procesów niezawodnych (liczba nieznana ale stała)
* kanały komunikacyjne zawodne, jednokierunkowe, bez FIFO
* topologia pierścienia
* komunikacja asynchroniczna

## Wymagania

Go (najlepiej 1.27.3), min. 1 komputer.

## Uruchomienie

### Budowanie

```
cd token-ring-node
go build .
```

### Uruchomienie

```
./token-ring-node [--init] <listen-port> <next-node-address> <next-node-port> [channel-fault-probability]
```

Flagi:
* `--init` - oznaczenie węzła jako rozpoczynającego algorytm

Parametry wywołania:
* `listen-port` - lokalny port nasłuchujący
* `next-node-address` - adres następnego węzła w pierścieniu
* `next-node-port` - port następnego węzła w pierścieniu
* `channel-fault-probability` (opcjonalnie) - prawdopodobieństwo gubienia wysyłanych wiadomości (domyślnie 0.1)

### Przykład

Węzeł 1:

```
./token-ring-node --init 1111 localhost 2222 0.0
```

Węzeł 2:

```
./token-ring-node 2222 localhost 3333 0.2
```

Węzeł 3:

```
./token-ring-node 3333 localhost 1111 0.7
```
