# Característica de um Corpo

**Característica:** A característica de um corpo $F$ é o menor inteiro positivo $n$ tal que $n \cdot 1 = 0$, se tal $n$ existir, e caso contrário é 0. Aqui $n \cdot 1$ significa $1 + 1 + \cdots + 1$ com $n$ parcelas.

## Somando repetidamente o elemento neutro

O ponto decisivo é que a definição soma cópias de 1, não elementos arbitrários. Se nenhum número positivo de cópias de 1 soma 0, o corpo tem característica 0; esse é o caso de $Q$, $R$, $C$ e de todo corpo que contém $Q$. Se algum número de fato soma zero, o menor desses números deve ser primo: se $n = ab$ com ambos os fatores menores, então $(a \cdot 1)(b \cdot 1) = 0$, o que um corpo não pode ter com ambos os fatores não nulos.

## Corpos primos e sua característica

Um corpo de característica $p$ contém uma cópia de $Z_p$ como seu subcorpo primo, obtida enviando $k$ em $k \cdot 1$. Um corpo de característica 0 contém uma cópia de $Q$. A característica é, portanto, ou 0 ou um número primo, nunca um número composto.

## Resolvido: F_9 tem característica 3, não 9

O corpo $F_9$ tem $9 = 3^2$ elementos.

1. Ele contém $F_3$ como seu subcorpo primo, e $1 + 1 + 1 = 0$ em $F_3$.
2. Nenhum número positivo menor de cópias de 1 soma zero.
3. Logo a característica é 3, enquanto a ordem do corpo é 9.

Ordem e característica são invariantes diferentes: todo corpo finito tem ordem $p^n$ e característica $p$, e o expoente $n$ não aparece na característica.
