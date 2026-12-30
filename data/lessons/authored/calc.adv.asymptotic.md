# Expansões assintóticas

Uma expansão assintótica aproxima uma função por uma série que não precisa convergir, julgada pelo seu resto.

## O significado de uma série assintótica

Uma série é assintótica a uma função quando o resto após um número finito de termos é menor que o último termo mantido.

A aproximação melhora por um tempo à medida que termos são adicionados, depois piora, de modo que a melhor truncagem ocorre perto do menor termo. A série pode divergir para todo valor do argumento.

Em \(x=10\) os dois primeiros termos da expansão da integral exponencial são 4,54e-6 e 4,09e-6.

## Integrando por partes repetidamente

A integração por partes repetida produz a série, cada passo diminuindo a potência do denominador e colocando um fatorial no numerador.

Para a integral exponencial a série é \(e^{-x}/x\) vezes a soma alternada de \(n!/x^{n}\). Os fatoriais crescem mais rápido que as potências.

Em \(x=10\) o décimo termo é 0,000363 do prefator e o décimo primeiro é 0,000399, de modo que os termos param de diminuir.

## Uma expansão desenvolvida

Em \(x=10\) o prefator é cerca de \(4,54\times 10^{-6}\). Manter uma, duas e três correções dá 4,086e-6, 4,177e-6 e 4,150e-6.

O valor verdadeiro é 4,157e-6, de modo que o erro cai abaixo de 1 por cento antes que os fatoriais assumam o controle.

Uma expansão é uma ferramenta para um argumento grande fixo, não uma representação convergente. O erro é controlado pelo primeiro termo omitido.
