# Jogos de potencial e equilíbrios de congestionamento

Os jogos de congestionamento modelam multidões escolhendo recursos compartilhados, em que o custo de cada usuário depende de quantos usuários compartilham o recurso. Eles admitem uma função potencial exata cuja variação sob um movimento unilateral é igual à variação de custo de quem se move. Como todo movimento de melhoria aumenta o potencial finito, os jogos de congestionamento sempre têm equilíbrios de Nash puros e a dinâmica de melhor resposta converge.

## Potencial exato e desvios unilaterais

Em um jogo de congestionamento com funções de latência de recurso $c_r(k)$, o potencial exato de Rosenthal é
$$\Phi(s)=\sum_{r}\sum_{m=1}^{k_r(s)}c_r(m),$$
em que $k_r(s)$ é o número de usuários do recurso $r$ no perfil $s$. Um jogador atualmente no recurso $r$ com $k$ usuários que se move para o recurso $r'$ com $j$ usuários altera seu custo em $c_{r'}(j+1)-c_r(k)$. Para latência linear $c_r(m)=a_r m$, a variação é $a_{r'}(j+1)-a_r k$, que é igual à variação de $\Phi$. Por exemplo, com $a=4$, $k=3$ e $j=1$, o movimento altera o custo em $4(2)-4(3)=-4$.

## Equilíbrios de congestionamento e custo social

Em um recurso com latência $a m$ usado por $k$ jogadores, cada jogador paga $ak$ e o custo social total é $k\cdot ak=ak^2$. Com dois recursos, o custo total de latência é
$$\text{SC}=a k_1^2+b k_2^2.$$
Por exemplo, se o recurso 1 tem $k_1=2$ usuários com inclinação 3 e o recurso 2 tem $k_2=4$ usuários com inclinação 1, o custo total é $3(2^2)+1(4^2)=12+16=28$. Um equilíbrio de Nash puro do jogo de congestionamento é um perfil no qual nenhum jogador pode reduzir seu próprio custo mudando unilateralmente de recurso.

## Valor do potencial de Rosenthal

Para latências lineares $c_r(m)=a_r m$, o potencial de Rosenthal soma os incrementos inteiros de latência:
$$\Phi(k_1,k_2)=a\sum_{m=1}^{k_1}m+b\sum_{m=1}^{k_2}m=\frac{a k_1(k_1+1)}2+\frac{b k_2(k_2+1)}2.$$
Para $a=2$, $k_1=3$, $b=5$, $k_2=2$, o valor é $2(3)(4)/2+5(2)(3)/2=12+15=27$. O potencial não é o mesmo que o custo social; ele acumula custos marginais e é construído de modo que movimentos unilaterais correspondam a diferenças de potencial.

## Definição

Um jogo de congestionamento tem um conjunto finito de jogadores $N$, um conjunto finito de recursos $R$ e funções de latência não decrescentes $c_r\colon\{0,1,\dots,|N|\}\to\mathbb{R}$ para cada $r\in R$. A estratégia $s_i\subseteq R$ é um subconjunto de recursos escolhido pelo jogador $i$, e o custo do jogador $i$ é
$$u_i^{\text{cost}}(s)=\sum_{r\in s_i}c_r(k_r(s)),\qquad k_r(s)=\#\{j\in N:r\in s_j\}.$$
Uma função potencial $\Phi\colon\prod_i S_i\to\mathbb{R}$ é exata se, para todo movimento unilateral de $s$ para $s'$ alterando apenas a estratégia do jogador $i$, $\Phi(s')-\Phi(s)=u_i^{\text{cost}}(s')-u_i^{\text{cost}}(s)$.

## Dedução

Considere mover um jogador do recurso $r$ com $k$ usuários para o recurso $r'$ com $j$ usuários. Seja $s$ o perfil antes do movimento e $s'$ depois. Em $\Phi$, a soma sobre o recurso $r$ perde seu $k$-ésimo termo $c_r(k)$ e a soma sobre $r'$ ganha seu $(j+1)$-ésimo termo $c_{r'}(j+1)$; todos os outros recursos permanecem inalterados. Portanto,
$$\Phi(s')-\Phi(s)=c_{r'}(j+1)-c_r(k)=u_i^{\text{cost}}(s')-u_i^{\text{cost}}(s).$$
Para latências lineares $c_r(m)=a_r m$, isso dá a forma fechada $\Phi=\sum_r a_r k_r(k_r+1)/2$ e a variação do movimento $a_{r'}(j+1)-a_r k$.

## Exemplo resolvido

Dois recursos têm latências $4m$ e $m$, ou seja, $a=4$ e $b=1$. Suponha que o recurso 1 tenha atualmente $k_1=3$ usuários e o recurso 2 tenha $k_2=1$ usuário. Um jogador no recurso 1 paga $4(3)=12$ e considera mudar para o recurso 2, onde entrar faz com que haja 2 usuários e o custo passa a ser $1(2)=2$, uma variação de $2-12=-10$. O custo social total antes do movimento é $4(9)+1(1)=37$; o potencial é $4(3)(4)/2+1(1)(2)/2=24+1=25$. Após o movimento, o custo social passa a ser $4(2^2)+1(2^2)=16+4=20$ e o potencial passa a ser $4(2)(3)/2+1(2)(3)/2=12+3=15$, uma redução de potencial de 10 que corresponde à redução de custo de quem se move.

## Contraexemplo

Nem todo jogo tem um potencial exato. Em um jogo de par-ou-ímpar com dois jogadores, as diferenças de pagamento em torno dos quatro movimentos unilaterais possíveis formam um ciclo: mover para a direita e depois para baixo aumenta o pagamento, enquanto mover para baixo e depois para a direita o diminui, de modo que nenhuma função escalar pode reproduzir todas as variações. Os jogos de congestionamento evitam isso porque a contribuição de cada recurso depende apenas do número de usuários e os custos marginais são simétricos entre os usuários.

### Erro comum

Os estudantes às vezes calculam o custo social somando apenas o custo marginal do último usuário em vez da latência de cada usuário, ou tratam o potencial como igual ao custo social. O custo social é $a k^2$ em um recurso linear, enquanto o potencial é $a k(k+1)/2$; eles coincidem apenas para $k=1$.

## Conceitos relacionados

Esta aula se baseia em Equilíbrio de Nash em estratégias puras.
