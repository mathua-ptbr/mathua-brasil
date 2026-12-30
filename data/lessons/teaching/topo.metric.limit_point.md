# Pontos de acumulação

**Ponto de acumulação:** Um ponto $x$ é um ponto de acumulação de um conjunto $A$ quando toda vizinhança de $x$ contém um ponto de $A$ diferente de $x$. O próprio ponto $x$ não precisa pertencer a $A$, e é por isso que os limites podem estar fora do conjunto.

## Toda vizinhança reencontra o conjunto

A definição é local e repetível: por menor que seja a bola em torno de $x$, ela ainda captura algum ponto de $A$. Em um espaço métrico, isso equivale a dizer que alguma sequência de pontos de $A$, todos diferentes de $x$, converge para $x$. Um ponto de $A$ que não é ponto de acumulação é isolado.

## Resolvido: o ponto de acumulação de 1/n

1. Tome $A = \{1/n : n \ge 1\}$.
2. Toda bola em torno de 0 tem raio $r > 0$ e contém algum $1/n$ assim que $n$ é suficientemente grande.
3. Nenhum $1/n$ é ponto de acumulação: uma bola de raio menor que a distância aos seus vizinhos não contém nenhum outro ponto de $A$.

Portanto, o único ponto de acumulação é 0, e 0 não pertence a $A$.

## Conjuntos fechados contêm seus pontos de acumulação

Um conjunto é fechado exatamente quando contém todos os seus pontos de acumulação. O intervalo $[0,1]$ é fechado porque os únicos limites de sequências contidas nele são pontos de $[0,1]$; o intervalo $(0,1]$ não é fechado porque 0 é um ponto de acumulação que ele omite. É por isso que a condição de fechado pode ser verificada com sequências em um espaço métrico.
