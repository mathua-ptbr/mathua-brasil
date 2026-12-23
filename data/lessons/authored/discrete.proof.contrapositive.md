# Prova por contrapositiva

A **contrapositiva** de \(p \to q\) é \(\lnot q \to \lnot p\). As duas são logicamente equivalentes, têm a mesma tabela-verdade, então provar uma prova a outra. Uma prova por contrapositiva assume \(\lnot q\) e deriva \(\lnot p\), e é a escolha certa quando a negação da conclusão é mais fácil de trabalhar do que a hipótese.

## A contrapositiva

Para a afirmação "se \(n\) é par então \(n^2\) é par", a contrapositiva é "se \(n^2\) é ímpar então \(n\) é ímpar". Nenhuma das duas é mais fácil aí. Para "se \(n^2\) é par então \(n\) é par", a prova direta não tem por onde pegar, um quadrado par não diz nada diretamente sobre \(n\), enquanto a contrapositiva assume \(n\) ímpar, escreve \(n = 2k+1\) e calcula \(n^2 = 4k^2+4k+1\), que é ímpar. Esse é o uso padrão: a contrapositiva transforma uma afirmação sobre um quadrado de volta em uma afirmação sobre sua raiz.

## Recíproca e inversa

Duas afirmações próximas **não** são equivalentes à original. A **recíproca** é \(q \to p\), e a **inversa** é \(\lnot p \to \lnot q\). Elas são equivalentes entre si (cada uma é a contrapositiva da outra), mas não à original: "se é um quadrado então é um retângulo" é verdadeira, enquanto sua recíproca "se é um retângulo então é um quadrado" é falsa.

Manter as três separadas é a habilidade prática. Uma prova da recíproca prova algo completamente diferente, e um erro comum é provar a recíproca alegando ter provado a original.

## Quando provar por ela em vez disso

Escolha a contrapositiva quando a hipótese é uma negação ou uma ausência ("\(x\) não é um quadrado perfeito") e a conclusão lhe dá algo concreto com que calcular. Escolha a contradição apenas quando precisar derivar uma afirmação e sua negação a partir da suposição, como na irracionalidade de \(\sqrt{2}\); a contrapositiva é a ferramenta mais precisa sempre que se aplica, porque deriva uma afirmação específica em vez de uma impossibilidade.
