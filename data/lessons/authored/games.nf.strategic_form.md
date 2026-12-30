# Jogos na forma normal e matrizes de pagamento

Um jogo na forma normal descreve a interação estratégica em uma única jogada: um conjunto finito de jogadores, o conjunto de estratégias disponíveis de cada jogador e uma função de pagamento que associa um número real a cada perfil de estratégias. Como o pagamento de cada jogador pode depender de todo o perfil, um jogo na forma normal é uma codificação compacta dos incentivos, e não uma sequência de movimentos. As matrizes de pagamento são a representação padrão para jogos de dois jogadores e tornam a dominância, as melhores respostas e o equilíbrio fáceis de ler.

## Matrizes de pagamento e perfis de estratégias

Para um jogo de dois jogadores com estratégias de linha $s_i$ e estratégias de coluna $t_j$, a entrada $(u_1(s_i,t_j),u_2(s_i,t_j))$ registra os pagamentos de ambos os jogadores no perfil $(s_i,t_j)$. Com $m$ linhas e $n$ colunas, a matriz tem $mn$ células e $2mn$ números de pagamento. Por exemplo, a matriz
$$\begin{pmatrix}(3,1)&(0,0)\\(1,3)&(2,2)\end{pmatrix}$$
tem quatro perfis puros: $(R_1,C_1)$, $(R_1,C_2)$, $(R_2,C_1)$ e $(R_2,C_2)$, com os pagamentos lidos diretamente da célula correspondente.

## Matrizes de pagamento de soma zero e níveis de segurança

Um jogo de soma zero satisfaz $u_2(s,t)=-u_1(s,t)$ para todo perfil, de modo que apenas a matriz de pagamento do jogador das linhas $A=(a_{ij})$ é necessária. O nível de segurança do jogador das linhas é o valor maximin $v_-=\max_i\min_j a_{ij}$: jogar a linha $i$ garante pelo menos $\min_j a_{ij}$, independentemente do jogador das colunas. Dualmente, o jogador das colunas pode limitar o jogador das linhas ao valor minimax $v_+=\min_j\max_i a_{ij}$. Tem-se sempre $v_-\le v_+$, e a igualdade vale exatamente quando existe um ponto de sela puro.

## Transformações de pagamento e equivalência estratégica

Uma transformação afim positiva $u_i'(s)=a\,u_i(s)+b$ com $a>0$ deixa inalterada a ordenação dos resultados de cada jogador, portanto não altera as melhores respostas, as estratégias dominadas nem os equilíbrios de Nash. Se um pagamento é $u$, então seu valor transformado é $au+b$; por exemplo, multiplicar 12 por 4 e somar 7 dá 55. Transformações monótonas que não são afins podem alterar equilíbrios em estratégias mistas mesmo quando preservam as melhores respostas puras, porque os pagamentos esperados combinam os pagamentos linearmente.

## Definição

Um jogo finito na forma normal com $n$ jogadores é uma tripla $G=(N,(S_i)_{i\in N},(u_i)_{i\in N})$ em que $N=\{1,\dots,n\}$ é um conjunto finito de jogadores, cada $S_i$ é um conjunto de estratégias finito e não vazio e $u_i\colon\prod_{j\in N}S_j\to\mathbb{R}$ é a função de pagamento do jogador $i$. Um perfil é um elemento $s=(s_1,\dots,s_n)$ do conjunto produto $S=\prod_i S_i$. O número de perfis puros é $\prod_i |S_i|$.

## Dedução

Para um jogo de dois jogadores, liste as estratégias de linha ao longo das linhas e as estratégias de coluna ao longo das colunas. Cada célula $(i,j)$ recebe o par $(u_1(s_i,t_j),u_2(s_i,t_j))$. Para um jogo de soma zero, faça $u_2=-u_1$, de modo que a garantia maximin do jogador das linhas é obtida tomando primeiro o mínimo das entradas de cada linha e depois o máximo sobre as linhas, enquanto o limite minimax do jogador das colunas toma o máximo de cada coluna e depois o mínimo sobre as colunas. Como todo mínimo de linha é no máximo todo máximo de coluna comparados pela mesma entrada, $\max_i\min_j a_{ij}\le \min_j\max_i a_{ij}$.

## Exemplo resolvido

Considere a matriz de soma zero
$$A=\begin{pmatrix}4&-1\\2&3\end{pmatrix}.$$
Os mínimos das linhas são $\min(4,-1)=-1$ e $\min(2,3)=2$, logo o valor maximin é $\max(-1,2)=2$. Os máximos das colunas são $\max(4,2)=4$ e $\max(-1,3)=3$, logo o valor minimax é $\min(4,3)=3$. Como $2<3$, não existe ponto de sela puro e é necessário jogar com estratégias mistas. Aplicando a transformação $u'=4u+7$ à entrada 2, obtém-se $4(2)+7=15$.

## Contraexemplo

O jogo
$$\begin{pmatrix}(1,1)&(0,0)\\(0,0)&(1,1)\end{pmatrix}$$
mostra que o número de perfis puros não é o mesmo que o número de equilíbrios: ele tem quatro células de perfil, mas dois equilíbrios de Nash puros. Do mesmo modo, a transformação $u\mapsto u^3$ é estritamente crescente, porém não afim, e em um jogo de moedas iguais $2\times2$, substituir os pagamentos $(1,-1)$ por $(1,-1)$ enquanto se transformam outras entradas de forma não linear pode alterar a probabilidade de mistura, ainda que a ordenação ordinal dos pagamentos de cada jogador permaneça inalterada.

### Erro comum

Um erro frequente é ler o pagamento do jogador das linhas a partir da segunda coordenada de cada célula, ou calcular o valor maximin tomando o mínimo de uma coluna. Fixe a convenção antes de qualquer cálculo: neste curso, a primeira coordenada pertence ao jogador das linhas, a garantia das linhas usa os mínimos das linhas e a garantia das colunas usa os máximos das colunas.

## Conceitos relacionados

Esta aula se apoia em Jogos de soma zero e na Lei da esperança total. Ela fornece a base para Dominância estrita e equilíbrios em estratégias dominantes, Correspondências de melhor resposta, Jogos na forma extensiva e conjuntos de informação, Jogos coalicionais com utilidade transferível e Regras de escolha social e paradoxo de Condorcet.
