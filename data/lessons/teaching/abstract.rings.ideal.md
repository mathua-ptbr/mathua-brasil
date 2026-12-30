# Ideais em Anéis

**Ideal:** $I \subseteq R$ é um ideal se for fechado sob adição e absorver a multiplicação: $r \cdot x \in I$ para todo $r \in R$, $x \in I$. Os ideais são exatamente os núcleos dos homomorfismos de anéis e exatamente o que os quocientes exigem.

## Resolvido: {0,1,2} falha em Z_6

Teste o fechamento sob adição módulo 6:
1. $2 + 2 = 4$ módulo 6.
2. 4 está fora de $\{0, 1, 2\}$.
3. Logo o conjunto não é fechado, portanto não é um ideal; um único cálculo o elimina.

Assim, as verificações de ideal falham rapidamente: uma única soma que escapa é uma refutação completa.

## Resolvido: 3Z passa em Z

Teste os dois axiomas para os múltiplos de 3:
1. Fechamento: $3a + 3b = 3(a+b)$ continua sendo múltiplo de 3.
2. Absorção: $r \cdot 3a = 3(ra)$ continua sendo múltiplo de 3, para qualquer inteiro $r$.
3. Logo $3Z$ é um ideal e $Z/3Z \cong Z_3$ é o quociente que ele constrói.

Assim, as duas verificações juntas certificam um ideal; o quociente é a recompensa.

## O ideal de termo constante nulo

Os polinômios em $R[x]$ com termo constante nulo formam um ideal (somas e múltiplos mantêm o termo constante nulo): é o núcleo da avaliação em 0, com quociente $R$.
