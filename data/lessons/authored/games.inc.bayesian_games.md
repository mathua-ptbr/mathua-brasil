# Jogos bayesianos e tipos privados

Jogos bayesianos modelam situações estratégicas nas quais os jogadores têm informação privada sobre seus próprios tipos ou pagamentos. Cada jogador conhece seu próprio tipo e mantém uma crença prévia comum sobre os tipos de todos os jogadores. As estratégias são funções dos tipos para as ações, e os pagamentos esperados são calculados pela média sobre a distribuição condicional dos tipos dos outros jogadores. Esse arcabouço é a base para modelos de leilões, sinalização, triagem e reputação.

## Tipos, crenças prévias e pagamentos esperados

Seja o tipo $\theta_i$ do jogador $i$ sorteado de um conjunto finito $\Theta_i$ com uma crença prévia comum $p(\theta)$. Quando o jogador $i$ tem pagamento $u_i(a,\theta)$, o pagamento esperado de uma ação dada uma crença prévia sobre o tipo binário do oponente com probabilidades $p$ e $1-p$ é
$$E[u]=\sum_\theta p(\theta)u(a,\theta).$$
Por exemplo, se o tipo alto ocorre com probabilidade de 60 por cento e uma ação paga 50 contra o tipo alto e 20 contra o tipo baixo, o pagamento esperado é $0,6(50)+0,4(20)=38$. Os jogadores condicionam ao seu próprio tipo ao escolher ações.

## Estratégias puras de planos contingentes ao tipo

Em um jogo bayesiano, a estratégia pura do jogador $i$ associa cada tipo possível $\theta_i\in\Theta_i$ a uma ação. Se o jogador $i$ tem $t_i$ tipos e $a_i$ ações por tipo, o número de estratégias puras é $a_i^{t_i}$. Em um jogo de dois jogadores, o número de perfis de estratégias puras é $a_1^{t_1}a_2^{t_2}$. Por exemplo, se o jogador 1 tem 2 tipos e 3 ações, enquanto o jogador 2 tem 1 tipo e 4 ações, há $3^2\cdot4^1=36$ perfis puros. O plano contingente ao tipo deve especificar uma ação mesmo para tipos que podem não se realizar.

## Pagamentos esperados ex ante e interinos

Um pagamento interino é calculado condicionalmente ao próprio tipo do jogador, enquanto um pagamento ex ante calcula a média dos pagamentos interinos sobre a distribuição prévia dos tipos. Se uma ação paga $u_t$ no tipo $t$ e há $n$ tipos igualmente prováveis, o pagamento ex ante é
$$\frac{1}{n}\sum_{t=1}^n u_t.$$
Por exemplo, com $n=4$ tipos igualmente prováveis e pagamentos 20, 26, 32, 38, a média é $(20+26+32+38)/4=29$. Quando os pagamentos formam uma progressão aritmética com primeiro termo $a$ e razão $b$, a média é $a+b(n-1)/2$.

## Definição

Um jogo bayesiano finito é uma tupla $G=(N,(\Theta_i)_{i\in N},p,(A_i)_{i\in N},(u_i)_{i\in N})$ em que $\Theta_i$ é o conjunto finito de tipos do jogador $i$, $A_i$ é o conjunto finito de ações do jogador $i$, $p\in\Delta(\prod_i\Theta_i)$ é uma crença prévia comum e $u_i\colon\prod_i A_i\times\prod_i\Theta_i\to\mathbb{R}$ é o pagamento do jogador $i$. Uma estratégia pura do jogador $i$ é uma função $s_i\colon\Theta_i\to A_i$. O pagamento esperado interino do jogador $i$ a partir do perfil de estratégias $s$, dado o tipo $\theta_i$, é $E_{\theta_{-i}\mid\theta_i}[u_i(s_i(\theta_i),s_{-i}(\theta_{-i}),\theta)]$.

## Dedução

A regra de Bayes fornece a distribuição condicional dos tipos dos oponentes dado o próprio tipo do jogador $i$:
$$p(\theta_{-i}\mid\theta_i)=\frac{p(\theta_i,\theta_{-i})}{p(\theta_i)}$$
sempre que $p(\theta_i)>0$. O jogador $i$ avalia uma ação somando os pagamentos sobre os tipos dos oponentes com essas probabilidades condicionais. O pagamento esperado ex ante é então obtido calculando a média dos pagamentos interinos sobre a distribuição marginal de tipos do jogador $i$, $p(\theta_i)$. Como as estratégias associam tipos a ações, a contagem de planos puros multiplica o número de ações de forma independente para cada um dos $t_i$ tipos, resultando em $a_i^{t_i}$.

## Exemplo resolvido

Um vendedor enfrenta um comprador cuja disposição a pagar é 100 com probabilidade de 40 por cento e 40 com probabilidade de 60 por cento. Se o vendedor anuncia o preço 80, vende apenas para o tipo alto, obtendo $(0,4)(80)+0,6(0)=32$. Anunciar o preço 40 vende para ambos os tipos e rende 40. Assim, o preço 40 gera receita esperada maior, embora o preço 80 extraia mais de um tipo. Se, em vez disso, o comprador escolhe se inspeciona o bem antes de comprar, uma estratégia contingente ao tipo especifica uma ação para o tipo alto e uma para o tipo baixo, produzindo automaticamente $2^2=4$ planos quando há duas ações e dois tipos.

## Contraexemplo

Uma estratégia que ignora a informação de tipo pode deixar de ser ótima quando os tipos têm pagamentos diferentes. Suponha que uma ação pague 20 para o tipo alto e 0 para o tipo baixo, enquanto outra pague 8 para ambos os tipos. A primeira ação é ótima para o tipo alto porque $20>8$, enquanto a segunda é ótima para o tipo baixo porque $8>0$. Uma única ação independente do tipo não pode ser melhor resposta para ambos os tipos simultaneamente, e é por isso que as estratégias bayesianas são contingentes ao tipo.

### Erro comum

Os estudantes às vezes calculam a média sobre todos os tipos ao determinar a melhor resposta de um tipo, em vez de condicionar ao próprio tipo do jogador. O problema interino condiciona a $\theta_i$, enquanto o problema ex ante calcula a média sobre $\theta_i$; misturar esses dois cálculos produz melhores respostas incorretas.

## Conceitos relacionados

Esta aula se baseia em Estratégias mistas e pagamentos esperados e no teorema de Bayes com crenças prévias. Ela fornece a base para o equilíbrio de Nash bayesiano.
