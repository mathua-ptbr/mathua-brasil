# Jogos globais e seleção de equilíbrio

Jogos globais perturbam um jogo de coordenação com um leve ruído privado sobre um estado subjacente. Carlsson e van Damme mostraram que, à medida que o ruído desaparece, muitas vezes emerge uma seleção única de equilíbrio, mesmo quando o jogo de informação completa no limite tem múltiplos equilíbrios. Os jogadores condicionam suas decisões a sinais privados, e as crenças a posteriori resultantes determinam limiares nítidos para atacar ou investir.

## Limiares de ataque em jogos de coordenação

Em um jogo de coordenação com estado $\theta$, atacar rende $\theta-c$, enquanto ficar de fora rende um pagamento externo $o$. Atacar é estritamente melhor quando
$$\theta-c>o\quad\Longleftrightarrow\quad \theta>c+o.$$
O menor estado inteiro no qual atacar é estritamente preferível é, portanto, $c+o+1$. Por exemplo, com custo $c=12$ e pagamento externo $o=5$, o limiar é 18. Estados acima de 18 sustentam o ataque, enquanto estados iguais ou abaixo de 18 sustentam ficar de fora em uma estratégia de limiar pura.

## Crenças a posteriori sobre os fundamentos

A crença de um jogador sobre o estado fundamental é uma distribuição sobre $\theta$. Se a posteriori é uniforme em $[a,b]$, sua média é
$$\mathbb{E}[\theta]=\frac{a+b}{2}.$$
Por exemplo, uma posteriori uniforme em $[20,60]$ tem média 40. Em jogos globais com ruído uniforme, os limiares de melhor resposta dependem das expectativas sobre o estado e das probabilidades de que os oponentes recebam sinais específicos. A média é uma estatística suficiente para decidir se o estado esperado ultrapassa um limiar de custo.

## Sinais ponderados e médias a priori

Quando a média a posteriori é uma média ponderada de um sinal privado $s$ e de uma média a priori $\mu$, com peso $p$ por cento sobre o sinal, então
$$\hat{\theta}=\frac{p}{100}s+\left(1-\frac{p}{100}\right)\mu.$$
Por exemplo, com $p=70$, $s=80$ e $\mu=50$, a média a posteriori é $0,7(80)+0,3(50)=71$. Um sinal mais preciso recebe peso maior. Em equilíbrio, cada jogador ataca quando sua média a posteriori privada ultrapassa o limiar de custo efetivo, o que produz um sinal de corte único sob as hipóteses de ruído dos jogos globais.

## Definição

Um jogo global de duas ações tem um fundamental desconhecido $\theta$ sorteado de uma distribuição a priori; cada jogador recebe um sinal privado $x_i=\theta+\varepsilon_i$ com distribuição de ruído $\varepsilon_i$ e escolhe uma ação em $\{0,1\}$. Os pagamentos são $u_i(1,1,\theta)=\theta$, $u_i(1,0,\theta)=-c$, $u_i(0,\cdot,\theta)=0$ a menos de normalização afim. Uma estratégia de limiar ataca quando o sinal privado (ou o estado esperado a posteriori) ultrapassa um corte $x^*$. No limite de ruído tendendo a zero, o corte único seleciona um equilíbrio do jogo de coordenação subjacente.

## Dedução

Dado um sinal privado $x$, o jogador forma uma distribuição a posteriori sobre $\theta$ e sobre os sinais dos oponentes. Se os oponentes usam uma estratégia de limiar com corte $x^*$, atacar é ótimo quando o pagamento esperado de atacar ultrapassa o pagamento de ficar de fora:
$$E[\theta\mid x]\Pr(\text{o oponente ataca}\mid x)-c\Pr(\text{o oponente não ataca}\mid x)\ge0.$$
Sob as hipóteses de ruído, o corte resolve a equação de indiferença e é único pela monotonicidade do lado esquerdo em $x$. No caso limite com estado comum e sem ruído, a mesma desigualdade se reduz a $\theta>c$ quando os oponentes atacam e a nenhum ataque quando os oponentes ficam de fora, capturando a seleção de equilíbrio por dominância iterada. As médias a posteriori decorrem da esperança elementar de uma distribuição uniforme ou ponderada.

## Exemplo resolvido

Em um jogo de coordenação, um jogador ataca com pagamento $\theta-c$ e fica de fora por $o$, com $c=9$ e $o=4$. O limiar é obtido por $\theta-c=o$, resultando em $\theta=13$, de modo que o menor estado inteiro para ataque estrito é 14. Se a posteriori do jogador para $\theta$ é uniforme em $[10,20]$, sua média é 15, que ultrapassa 13, então atacar é preferível em expectativa. Se o intervalo uniforme a posteriori fosse $[8,16]$, sua média seria $12<13$ e ficar de fora seria preferível sob essa comparação de médias.

## Contraexemplo

A informação privada não elimina a multiplicidade quando o ruído é grande demais ou quando múltiplos equilíbrios permanecem simétricos. Em um jogo de coordenação com informação completa em que $\theta$ é conhecido e está na faixa em que tanto atacar todos quanto ficar de fora todos podem ser equilíbrios, dependendo das crenças sobre os oponentes, selecionar um equilíbrio exige uma teoria das crenças. Jogos globais fornecem seleção única apenas sob condições específicas de ruído e pagamento, como regiões de dominância em estados extremos; sem essas regiões, a lógica do corte pode falhar.

### Erro comum

Os estudantes às vezes comparam o sinal privado diretamente com o custo sem atualizar pela priori ou pelo ruído, ou calculam o limiar usando a direção errada da desigualdade. Separe o corte de informação completa do cálculo da média a posteriori e verifique se o pagamento de ataque inclui a chance de os oponentes também atacarem.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Nash bayesiano.
