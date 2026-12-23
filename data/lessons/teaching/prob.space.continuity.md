# Continuidade da Probabilidade

**Continuidade por baixo:** Se os eventos $A_1 \subseteq A_2 \subseteq \cdots$ crescem para uma união $A$, então $P(A_n)$ tende a $P(A)$.

## Sequências crescentes

A união de uma sequência crescente pode ser escrita como uma união disjunta dos incrementos: o primeiro evento, depois cada novo evento com o anterior removido. A aditividade enumerável se aplica a esses incrementos disjuntos, e a série resultante tem somas parciais exatamente iguais a $P(A_n)$. Deixar $n$ crescer fornece o limite, e é por isso que a continuidade não é um axioma extra, mas um teorema sobre os axiomas originais.

## Exemplo resolvido: uma união geométrica

Sejam os eventos encaixados com $P(A_n) = 1 - 2^{-n}$. A sequência cresce para probabilidade um, então a união tem probabilidade um, ainda que nenhum $A_n$ isolado jamais a atinja. A continuidade torna a afirmação limite significativa: a probabilidade da união inteira é o limite das probabilidades finitas, não um valor assumido em alguma etapa finita.

## Continuidade por cima

Para uma sequência decrescente $A_1 \supseteq A_2 \supseteq \cdots$ com interseção $A$, o mesmo argumento aplicado aos complementos fornece $P(A_n) \to P(A)$, desde que o primeiro evento tenha probabilidade finita. A condição de finitude não é decorativa: com uma medida inicial infinita, subtrair limites pode produzir uma forma indeterminada. As duas direções juntas são chamadas de continuidade da probabilidade.
