# O Teste de Miller-Rabin

**Teste de Miller-Rabin:** Escreva $n-1 = 2^s d$ com $d$ ímpar. Para uma base $a$, calcule $a^d \bmod n$; se o resultado for 1 ou $-1$, a base passa; caso contrário, eleve ao quadrado repetidamente até $s-1$ vezes, e a base passa se um $-1$ aparecer. Se nenhum $-1$ aparecer, $a$ é uma testemunha de que $n$ é composto.

## Primos prováveis fortes

Um número que passa para uma base é um primo provável forte para aquela base. Todo primo passa para toda base coprima a ele; um composto que passa é um pseudoprimo forte. O teste fortalece a congruência de Fermat ao examinar as raízes quadradas de 1 que aparecem no caminho até $a^{n-1}$.

## Resolvido: uma base que expõe o 9

1. Tome $n = 9$, então $n-1 = 8 = 2^3 \cdot 1$, com $s = 3$ e $d = 1$.
2. Para a base $a = 2$, $2^1 = 2$, depois $2^2 = 4$, depois $2^4 = 7 \pmod 9$; nenhum $-1$ aparece.
3. Logo, 2 é uma testemunha e 9 é composto.

## Controle de erro e testemunhas

Uma única base que passa não é prova. Para um composto $n$, no máximo um quarto das bases são mentirosas, então $k$ bases aleatórias independentes deixam uma probabilidade de falso positivo de no máximo $4^{-k}$. Variantes determinísticas usam um conjunto fixo pequeno de bases que é suficiente até um limite estabelecido. Os números de Carmichael derrotam o teste de Fermat, mas não o de Miller-Rabin.
