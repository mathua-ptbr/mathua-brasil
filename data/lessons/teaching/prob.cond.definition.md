# Probabilidade Condicional

**Probabilidade condicional** é a chance de um evento depois que o espaço amostral foi restringido a outro evento.

## Condicionar a um evento

Para eventos $A$ e $B$ com $P(B)>0$, a probabilidade condicional de $A$ dado $B$ é
$$P(A \mid B) = \frac{P(A \cap B)}{P(B)}.$$
O denominador reescala a probabilidade de modo que os resultados fora de $B$ não contam mais. Condicionar, portanto, não é uma nova regra de probabilidade. É a regra comum aplicada ao espaço amostral menor $B$.

## A fórmula da probabilidade condicional

Uma escola tem 40 alunos na banda, e 6 deles também tocam na orquestra. Se um membro da banda é escolhido ao acaso, a chance de que o aluno também toque na orquestra é
$$P(\text{orquestra} \mid \text{banda}) = \frac{6}{40} \Big/ \frac{40}{40} = \frac{6}{40} = 0,15.$$
O numerador conta os alunos nos dois grupos. O denominador conta apenas os alunos do grupo condicionante, então alunos fora da banda nunca entram no cálculo.

## Atualizar um espaço amostral

Uma tabela de dupla entrada torna visível o espaço amostral restrito. Coloque o evento condicionante em uma linha ou coluna, depois divida a contagem conjunta pelo total dessa linha ou coluna. Se 25 alunos praticam um esporte, e 10 desses também tocam um instrumento, então
$$P(\text{instrumento} \mid \text{esporte}) = \frac{10}{25} = 0,4.$$
A mesma tabela também fornece $P(\text{esporte} \mid \text{instrumento})$ com um denominador diferente. Inverter a condição inverte qual total é usado, e é por isso que $P(A \mid B)$ e $P(B \mid A)$ geralmente são diferentes.
