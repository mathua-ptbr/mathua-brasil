# Sequências conjuntamente típicas e lema de empacotamento

A tipicidade conjunta descreve pares de sequências cujo comportamento empírico corresponde a uma distribuição conjunta. O lema de empacotamento conta quantas palavras-código podem ter conjuntos de decodificação típicos disjuntos e prova a etapa de atingibilidade da codificação de canal.

## Pares conjuntamente típicos

Sejam $(X,Y)$ com lei conjunta $p(x,y)$ sobre alfabetos finitos e seja $\epsilon>0$. O conjunto conjuntamente típico $A_\epsilon^{(n)}$ consiste em pares $(x^n,y^n)$ tais que a autoinformação conjunta está dentro de $n\epsilon$ de $nH(X,Y)$ e, usualmente, também cada sequência marginal é típica para sua lei marginal. Para pares iid extraídos de $p(x,y)$, o AEP conjunto fornece
$$\Pr\bigl((X^n,Y^n)\in A_\epsilon^{(n)}\bigr)\to 1\quad\text{as }n\to\infty.$$
Todo par conjuntamente típico tem probabilidade entre $2^{-n(H(X,Y)+\epsilon)}$ e $2^{-n(H(X,Y)-\epsilon)}$.

## Tamanho do conjunto conjuntamente típico

Somando o limitante inferior de probabilidade sobre o conjunto conjuntamente típico e usando que a probabilidade total é no máximo um, obtém-se
$$|A_\epsilon^{(n)}|\le 2^{n(H(X,Y)+\epsilon)}.$$
Para um $x^n$ típico fixado, o número de $y^n$ conjuntamente típicos com ele é no máximo $2^{n(H(Y\mid X)+\epsilon)}$, pois todos esses pares compartilham o mesmo $x^n$ e as probabilidades condicionais estão limitadas pela janela típica conjunta. Essa contagem condicional é o volume usado na decodificação: procurando apenas dentro da nuvem típica condicional para um $y^n$ recebido, restam apenas cerca de $2^{n(H(Y\mid X)+\epsilon)}$ candidatos entre todas as entradas típicas.

## O lema de empacotamento e suas consequências

Gere $M=2^{nR}$ palavras-código $X^n(m)$ independentemente de $p_X$. Para uma mensagem fixada e a saída do canal, a probabilidade de que uma palavra-código independente seja conjuntamente típica com a saída é limitada por $2^{-n(I(X;Y)-\epsilon)}$ para $n$ grande. Uma cota de união sobre as outras $M-1$ palavras-código fornece
$$P_e\le (M-1)2^{-n(I(X;Y)-\epsilon)}+o(1),$$
que tende a zero sempre que $R<I(X;Y)$. Maximizando sobre as distribuições de entrada, $I(X;Y)$ é elevada à capacidade $C$ e prova-se a atingibilidade de toda taxa abaixo da capacidade.

## Exemplo resolvido

Tome comprimento de bloco $n=4$, entropia conjunta $H(X,Y)=3/2$ bits e tolerância $\epsilon=1/2$. Um par conjuntamente típico tem probabilidade entre $2^{-4(2)}=2^{-8}=1/256$ e $2^{-4(1)}=2^{-4}=1/16$, de modo que o conjunto conjuntamente típico tem tamanho no máximo $2^{4(2)}=2^8=256$. Se a informação mútua é $I=1$ bit e fixamos a tolerância $\epsilon=1/4$, o expoente de empacotamento é $n(I-\epsilon)=4\cdot 3/4=3$ bits, então o empacotamento suporta cerca de $2^3=8$ mensagens com erro tendendo a zero na contabilidade assintótica ideal.

## Contraexemplo

O conjunto conjuntamente típico não é o produto cartesiano dos conjuntos típicos marginais. Sejam $X$ e $Y$ ambos $n$ bits justos com $Y=X$. Cada conjunto típico marginal tem cerca de $2^n$ sequências, então seu produto cartesiano tem $2^{2n}$ pares. Mas o conjunto conjuntamente típico para $p(x,y)$ com $Y=X$ contém apenas os $2^n$ pares da diagonal, menor por um fator $2^n$. Ignorar a correlação e multiplicar os volumes marginais superestima exponencialmente os candidatos de decodificação.

### Erro comum

Um erro comum é limitar o número de palavras-código por $2^{nH(Y)}$ ou $2^{nH(X,Y)}$ em vez do expoente de informação mútua $2^{nI(X;Y)}$. Outro erro é omitir a tolerância $\epsilon$ ou tratar a tipicidade conjunta como uma restrição determinística sobre toda sequência, em vez de um evento de alta probabilidade para o par aleatório.

## Conceitos relacionados

Esta aula se baseia em conjuntos típicos e leva à atingibilidade da codificação, ao lema de empacotamento e aos expoentes de erro.
