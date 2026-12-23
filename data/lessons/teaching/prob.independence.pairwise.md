# Independência dois a dois e mútua

**Independência:** Os eventos $A$ e $B$ são independentes quando $P(A \cap B) = P(A)P(B)$. Uma família é mutuamente independente quando toda subcoleção satisfaz a regra do produto.

## A regra do produto

A independência é uma condição multiplicativa, não a ausência de uma relação em palavras simples. Ela diz que saber que um evento ocorreu não altera a probabilidade do outro. Dois eventos com probabilidade positiva são independentes exatamente quando $P(B \mid A) = P(B)$, que é a mesma equação escrita após dividir por $P(A)$.

## Resolvido: dois a dois não é mútua

Jogue duas moedas honestas. Seja $A$ o evento de a primeira moeda dar cara, $B$ o de a segunda dar cara, e $C$ o evento de as duas moedas coincidirem. Cada par é independente, mas os três não são mutuamente independentes: uma vez conhecidos $A$ e $B$, $C$ fica determinado, de modo que $P(A \cap B \cap C) = 1/4$ enquanto $P(A)P(B)P(C) = 1/8$. A independência dois a dois é estritamente mais fraca que a independência mútua.

## Independência e disjunção

Dois eventos disjuntos com probabilidade positiva são dependentes, porque a ocorrência de um descarta o outro. Independência e disjunção são fáceis de confundir e significam coisas quase opostas: eventos disjuntos não podem ocorrer ambos, enquanto eventos independentes não carregam informação um sobre o outro. Um modelo que assume silenciosamente uma quando queria dizer a outra está errado quanto à forma dos seus dados.
