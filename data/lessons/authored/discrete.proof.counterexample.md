# Refutação por contraexemplo

Uma afirmação universal \(\forall x\, P(x)\) é refutada por um único \(x\) com \(\lnot P(x)\). Esse é todo o método: nenhum argumento sobre o caso geral é necessário, e uma testemunha vale tanto quanto mil.

## Uma testemunha é suficiente

A afirmação "todo número ímpar é primo" falha em \(x = 9\), pois \(9 = 3 \cdot 3\). A afirmação "\(n^2 + n + 41\) é primo para todo inteiro positivo \(n\)" é mais interessante, porque o contraexemplo está longe do início.

Um contraexemplo também deve ser verificado em relação aos quantificadores da afirmação: "para todo inteiro positivo" exclui o 0, e uma testemunha em 0 não a refutaria. Ler o domínio com atenção faz parte do método.

## O polinômio de Euler

O polinômio de Euler \(f(n) = n^2 + n + 41\) é primo para todo \(n\) de 0 a 39. Os valores são pequenos e a sequência é longa, e é por isso que o polinômio é famoso como armadilha: um estudante que verifica os dez primeiros valores vê primos e conclui demais.

Em \(n = 40\) o valor é \(1600 + 40 + 41 = 1681 = 41^2\), então a afirmação falha. A falha não é acidente: \(f(c-1) = (c-1)^2 + (c-1) + c = c^2\) para a constante \(c\), então um polinômio dessa forma sempre falha em \(n = c-1\), e a parte interessante é que todo valor menor é primo.

## Procurando a primeira falha

Encontrar o menor contraexemplo significa percorrer e parar na primeira falha, o que é um cálculo e não uma prova. Vale a pena fazer explicitamente: testar \(1, 2, 3, \dots\) em ordem, e a resposta é o primeiro índice cujo valor se fatora.

Para \(n^2 + n + 11\) a sequência termina em \(n = 10\), onde \(100 + 10 + 11 = 121 = 11^2\); para \(n^2 + n + 17\) termina em \(n = 16\), onde o valor é \(289 = 17^2\). O padrão \(n = c-1\) fornece a fatoração, e a varredura confirma que nada falhou antes.
