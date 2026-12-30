# Teorema da existência de Nash para jogos finitos

O teorema de Nash garante que todo jogo finito na forma normal tem pelo menos um equilíbrio de Nash em estratégias mistas. O resultado é um teorema de ponto fixo para uma aplicação contínua em um conjunto compacto e convexo. Ele explica por que as estratégias mistas são essenciais: sem elas, jogos finitos como o jogo dos centavos não teriam equilíbrio algum.

## Simplexos de estratégias mistas e dimensão do produto

Um jogador com $m$ estratégias puras tem estratégias mistas que formam o simplex de dimensão $(m-1)$
$$\Delta_m=\left\{(p_1,\dots,p_m):p_j\ge0,\ \sum_{j=1}^m p_j=1\right\}.$$
Para $n$ jogadores com $m$ estratégias cada, o produto dos simplexos tem dimensão $n(m-1)$. Por exemplo, dois jogadores com cinco estratégias cada têm $2(5-1)=8$ parâmetros de probabilidade livres. Esse conjunto produto é compacto e convexo, que é o cenário geométrico para o teorema do ponto fixo de Kakutani ou de Brouwer.

## Pontos fixos de melhor resposta

Para um jogo finito, a correspondência de melhor resposta $BR\colon\prod_i\Delta(S_i)\rightrightarrows\prod_i\Delta(S_i)$ é não vazia, tem valores convexos e é semicontínua superiormente, porque o pagamento esperado de cada jogador é linear em sua própria mistura. O teorema do ponto fixo de Kakutani fornece então um ponto fixo $\sigma^*\in BR(\sigma^*)$, que é precisamente um equilíbrio de Nash. O número de parâmetros de probabilidade livres em um jogo de dois jogadores com $m$ e $n$ estratégias puras é $(m-1)+(n-1)$, medindo a dimensão do domínio no qual o ponto fixo é procurado.

## Jogos finitos e contagem de perfis puros

A existência é enunciada para jogos finitos, em que cada $S_i$ é finito. Antes de passar às estratégias mistas, um jogo com três jogadores tendo $a,b,c$ estratégias puras tem $abc$ perfis puros; por exemplo, $2\cdot3\cdot4=24$. A extensão mista mantém os mesmos jogadores e substitui cada simplexo de estratégias puras por um simplexo de probabilidades, de modo que a contagem finita de perfis puros é o número de entradas de pagamento que definem o jogo antes da mistura.

## Definição

Um jogo finito na forma normal tem $N$ finito e cada $S_i$ finito. Sua extensão mista substitui cada $S_i$ por $\Delta(S_i)$ e estende cada função de pagamento multilinearmente:
$$U_i(\sigma)=\sum_{s\in S}\left(\prod_j\sigma_j(s_j)\right)u_i(s).$$
O teorema da existência de Nash afirma que todo jogo finito na forma normal tem pelo menos um equilíbrio de Nash em estratégias mistas $\sigma^*$ satisfazendo $U_i(\sigma_i^*,\sigma_{-i}^*)\ge U_i(\sigma_i,\sigma_{-i}^*)$ para todo jogador $i$ e toda $\sigma_i\in\Delta(S_i)$.

## Dedução

Para cada $\sigma$, defina o conjunto de melhor resposta $BR(\sigma)=\prod_i\arg\max_{\sigma_i\in\Delta(S_i)}U_i(\sigma_i,\sigma_{-i})$. Cada fator é não vazio porque uma função contínua em um simplexo compacto atinge um máximo. Como $U_i$ é linear em $\sigma_i$, cada fator é convexo. O teorema do máximo para as funções de pagamento contínuas fornece a semicontinuidade superior da correspondência. O teorema do ponto fixo de Kakutani para um conjunto não vazio, compacto e convexo e uma correspondência de valores convexos e semicontínua superiormente fornece então $\sigma^*\in BR(\sigma^*)$. Assim, nenhum jogador pode ganhar com um desvio unilateral.

## Exemplo resolvido

No jogo dos centavos
$$\begin{pmatrix}(1,-1)&(-1,1)\\(-1,1)&(1,-1)\end{pmatrix}$$
nenhum jogador tem um par de melhor resposta puro, mas misturar 50-50 produz pagamento esperado 0 a partir de qualquer estratégia pura para ambos os jogadores, de modo que o único equilíbrio é o perfil totalmente misto. A estratégia mista de cada jogador está no simplexo unidimensional $\Delta_2$, e o espaço de estratégias produto é um segmento de dimensão $(2-1)+(2-1)=2$. A correspondência de melhor resposta leva o segmento nele mesmo com um ponto fixo em seu ponto médio.

## Contraexemplo

A existência pode falhar quando os conjuntos de estratégias são infinitos e as funções de pagamento carecem de continuidade ou compacidade. Considere um jogo em que cada jogador escolhe um número inteiro positivo e o jogador que escolhe o maior inteiro ganha 1, enquanto o menor perde 1. Todo perfil candidato pode ser melhorado escolhendo um a mais, de modo que não existe equilíbrio puro nem misto. A finitude dos conjuntos de estratégias no teorema de Nash, portanto, não é uma hipótese cosmética.

### Erro comum

Os estudantes às vezes interpretam o teorema de Nash como afirmando que existe um equilíbrio puro, ou pensam que o teorema exige que os pagamentos sejam de soma zero. Ele garante um equilíbrio misto para todo jogo finito e usa apenas a finitude mais a estrutura linear do pagamento esperado.

## Conceitos relacionados

Esta aula se baseia no princípio da indiferença e na enumeração de suportes. Ela fornece a base para o equilíbrio correlacionado e as restrições lineares.
