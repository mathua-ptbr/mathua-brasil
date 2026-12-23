# Formas de argumento válidas e falácias

Um argumento é uma lista de premissas e uma conclusão, e é **válido** quando toda atribuição que torna as premissas verdadeiras também torna a conclusão verdadeira. A validade nada diz sobre se as premissas são de fato verdadeiras: é uma afirmação sobre a forma da inferência.

## Formas válidas

Duas formas fazem a maior parte do trabalho. O **modus ponens** tem premissas \(p \to q\) e \(p\), e conclui \(q\). O **modus tollens** tem premissas \(p \to q\) e \(\lnot q\), e conclui \(\lnot p\). Ambos são válidos pelo mesmo motivo: a implicação exclui exatamente um caso, \(p\) verdadeiro com \(q\) falso, então excluir qualquer uma das metades desse caso força a outra.

O silogismo disjuntivo, \(p \lor q\) com \(\lnot p\) concluindo \(q\), é a terceira forma que vale a pena nomear. Cada uma é um fato de tabela-verdade antes de ser uma regra de raciocínio.

## As duas falácias

A **afirmação do consequente** toma \(p \to q\) e \(q\) e conclui \(p\). É inválida: \(q\) pode ser verdadeiro por causa de outra coisa. A chuva molha o chão, e um aspersor também, então "o chão está molhado" não estabelece chuva.

A **negação do antecedente** toma \(p \to q\) e \(\lnot p\) e conclui \(\lnot q\). É inválida pelo mesmo motivo na direção oposta: a implicação nada diz sobre o que acontece quando \(p\) é falso.

## Lendo um argumento

Para classificar um argumento, escreva-o na forma padrão e compare-o com as formas que você conhece. As premissas "se a máquina está ligada então a luz está verde" e "a luz está verde", com conclusão "a máquina está ligada", correspondem à afirmação do consequente: é inválido, e uma atribuição como contraexemplo, máquina desligada, luz verde, satisfaz ambas as premissas e falsifica a conclusão.

As mesmas duas premissas com a conclusão "se a luz não está verde então a máquina está desligada" é a contrapositiva da primeira premissa, e esse argumento é válido porque apenas reafirma a premissa.
