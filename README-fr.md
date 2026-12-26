# decimal [![Test](https://github.com/ericlagergren/decimal/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/ericlagergren/decimal/actions/workflows/test.yml) [![GoDoc](https://pkg.go.dev/badge/github.com/ericlagergren/decimal/v4.svg)](https://pkg.go.dev/github.com/ericlagergren/decimal/v4)

Decimal est une logithèque décimal virgule flottante, avec haute performance et
précision arbitrarie que mettre en œuvre la spécification
[General Decimal Arithmetic](http://speleotrove.com/decimal/).

## Les fonctions

 * Valeur zéros sont sûr utiliser.
 * Multiple modes de fonctionnement.
 * Haute performance.
 * Une logithèque mathématiques avec fonctions élémentaires et trigonométriques,
   fraction continues, et beaucoup plus.
 * Un API familier et idiomatique.

## Installation

`go get github.com/ericlagergren/decimal/v4`

Pour passer à la v4, mettez à jour les chemins d’importation du paquet
principal et de ses sous-paquets (par exemple, `github.com/ericlagergren/decimal/v4/math`).
Exécutez ensuite `go mod tidy`.

## Documentation

[Godoc](https://pkg.go.dev/github.com/ericlagergren/decimal/v4)

## Gestion des versions

`decimal` utilise la gestion sémantique de la version. Voir les
[tags](https://github.com/ericlagergren/decimal/tags) pour les versions publiées.

`decimal` ne prend en charge que le deux versions plus récentes.

## Licence

La [BSD 3-clause](https://github.com/ericlagergren/decimal/blob/master/LICENSE)
