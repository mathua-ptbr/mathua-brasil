# Tautologias, contradições e contingências

Toda fórmula em \(n\) variáveis tem uma tabela-verdade com \(2^n\) linhas, e a fórmula se enquadra em exatamente uma de três classes, dependendo de quais linhas a satisfazem: **tautologia** se todas a satisfazem, **contradição** se nenhuma a satisfaz, e **contingente** se algumas a satisfazem e outras não.

## As três classes

As classes são exaustivas e exclusivas: uma fórmula não pode ser satisfeita por todas as linhas e por nenhuma ao mesmo tempo, então classificá-la é uma questão de contar as linhas satisfeitas. Vale destacar a distinção vazia: uma contradição não é o mesmo que uma afirmação falsa sob uma atribuição, e uma tautologia não é simplesmente verdadeira sob a atribuição que o estudante por acaso testou.

Duas fórmulas são logicamente equivalentes exatamente quando seu bicondicional é uma tautologia, e é por isso que a classificação é a ferramenta por trás da equivalência.

## Decidir pela tabela-verdade

Escreva uma coluna para cada subfórmula e depois preencha as linhas. Para \((p \land q) \to p\), o antecedente \(p \land q\) é verdadeiro apenas na linha em que ambos são verdadeiros, e \(p\) é verdadeiro nessa linha, então a implicação é verdadeira nas quatro linhas: uma tautologia.

Para \(p \land \lnot p\), nenhuma linha torna ambos os conjuntos verdadeiros, então a fórmula é falsa nas quatro linhas: uma contradição. Para \(p \to q\), a implicação falha apenas na linha em que \(p\) é verdadeiro e \(q\) é falso, então as outras três a satisfazem: contingente.

## Por que a classificação importa

A classificação transforma várias perguntas em uma só. Perguntar se uma fórmula é uma tautologia, se sua negação é uma contradição e se ela é implicada pelo conjunto vazio de premissas são a mesma pergunta sobre a mesma coluna da tabela.

Ela também separa duas afirmações que soam parecidas: "verdadeira neste caso" é uma afirmação sobre uma linha, e "verdadeira em todas as linhas" é a classificação. Um estudante que verifica uma linha verificou um caso, não a fórmula.
