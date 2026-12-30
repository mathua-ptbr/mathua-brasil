# Anéis Quocientes

**Anel quociente:** Para um ideal $I \subseteq R$, as classes laterais $R/I$ formam um anel sob $(a+I) + (b+I) = (a+b)+I$ e de forma análoga para a multiplicação. O ideal absorve exatamente a ambiguidade que os representantes introduzem.

## Resolvido: Z/6Z tem seis elementos

Liste as classes laterais de $6\mathbb Z$:
1. $0 + 6\mathbb Z, 1 + 6\mathbb Z, \dots, 5 + 6\mathbb Z$: seis classes laterais distintas.
2. $6 + 6\mathbb Z = 0 + 6\mathbb Z$: a sétima retorna ao início.
3. Logo $Z/6Z = \{0, 1, 2, 3, 4, 5\}$ com aritmética módulo 6, nada mais.

Assim, quocientar os inteiros por $n\mathbb Z$ apenas constrói a aritmética do relógio.

## Resolvido: 2Z/4Z tem dois elementos

Quociente os inteiros pares pelos múltiplos de 4:
1. Classes laterais: o próprio $2\mathbb Z$ (pares congruentes a 0 módulo 4) e $2 + 4\mathbb Z$ (pares congruentes a 2 módulo 4).
2. Duas classes laterais, e dobrar a que não é a identidade retorna: $2 + 2 = 4 \in 4\mathbb Z$.
3. Logo $2\mathbb Z/4\mathbb Z \cong Z_2$: até o quociente de um anel sem unidade por um ideal se comporta bem.

Assim, a contagem de classes laterais funciona de modo uniforme: conte as partes e leia a estrutura.

## Os ideais controlam os quocientes

Ideal maior significa menos classes laterais: $Z/2Z$ tem 2 elementos, enquanto $Z/6Z$ tem 6. O ideal é o botão que ajusta o tamanho do quociente.
