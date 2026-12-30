# Contagem de divisores

## A partir de uma fatoração

O número de divisores positivos decorre apenas da fatoração em primos: cada divisor é construído escolhendo, para cada primo, quantas de suas cópias incluir. Um divisor é, portanto, uma escolha por primo.

Assim, contar divisores é contar as combinações dessas escolhas, e nenhum divisor precisa ser listado.

## Escolhendo um expoente para cada primo

Para um primo elevado a uma potência, as escolhas disponíveis vão desde não incluir nenhuma de suas cópias até incluir todas elas, o que dá uma opção a mais que o expoente. As contagens se multiplicam entre os primos porque as escolhas para primos diferentes são independentes.

Para um número cuja fatoração é um quadrado, isso resulta em uma contagem ímpar de divisores, e é por isso que um quadrado perfeito é o único tipo de número com uma quantidade de pares igual a um quadrado.

## Por que os expoentes se multiplicam

Escolher um expoente para um primo não restringe as escolhas para outro, então o número de escolhas combinadas é o produto das contagens individuais. Esse é o princípio multiplicativo, e é o mesmo raciocínio por trás da contagem de resultados de eventos independentes.

Vale a pena ler a fórmula dessa forma em vez de memorizá-la: a contagem de divisores é um produto de opções, e cada opção é um expoente entre zero e a potência do primo.
