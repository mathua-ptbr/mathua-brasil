# Modelos de Ricker e Beverton-Holt em tempo discreto

Muitas populações se reproduzem em gerações não sobrepostas, de modo que a abundância é atualizada por uma equação de diferenças em vez de uma equação diferencial. O mapa de Ricker permite sobrecompensação em alta densidade e o mapa de Beverton-Holt produz compensação monótona em direção à capacidade de suporte. Ambos têm pontos fixos positivos cuja estabilidade local é controlada por uma derivada ou multiplicador.

## Hipóteses do modelo

Um mapa discreto tem a forma $N_{t+1}=F(N_t)$ com $N_t \ge 0$ e $t$ uma geração inteira. O mapa de Ricker é $N_{t+1}=N_t e^{r(1-N_t/K)}$ com $r>0$ e $K>0$. O mapa de Beverton-Holt é $N_{t+1}=\frac{RN_t}{1+(R-1)N_t/K}$ com $R>1$ e $K>0$. As populações são fechadas, todos os indivíduos se reproduzem no mesmo censo discreto e os parâmetros são constantes.

## Dedução

### Mapa de Ricker e sobrevivência dependente da densidade

No mapa de Ricker $F(N)=N e^{r(1-N/K)}$. Em baixa densidade $F(N)/N\approx e^r>1$, então a população cresce; em $N=K$ o fator $e^{r(1-1)}=1$ dá $F(K)=K$. Diferentemente da equação logística contínua, o mapa não é monótono em $N$ para todo $r$: derivando $F'(N)=e^{r(1-N/K)}(1-rN/K)$ mostra que $F'$ se torna negativa quando $N>K/r$, de modo que densidades grandes podem derrubar a próxima geração. Essa sobrecompensação é biologicamente plausível quando uma coorte enorme esgota o alimento dos sobreviventes.

## Mapa de Beverton-Holt e compensação

O mapa de Beverton-Holt $F(N)=\frac{RN}{1+(R-1)N/K}$ tem ponto fixo $K$ porque $F(K)=\frac{RK}{1+R-1}=K$. Sua derivada é $F'(N)=\frac{R}{[1+(R-1)N/K]^2}$. Em $N=0$ a derivada é $R>1$ e em $N=K$ é $F'(K)=\frac{R}{R^2}=\frac{1}{R}\in(0,1)$. Assim, $K$ é localmente estável para todo $R>1$ e o mapa é crescente, de modo que não há ciclos nem caos. O fator de multiplicação em baixa densidade é $R$, enquanto o teto assintótico é $K$. Em comparação com Ricker, Beverton-Holt supõe competição por scramble sem colapsos sobrecompensatórios.

## Pontos fixos e multiplicadores de mapas discretos

Para um mapa unidimensional $N_{t+1}=F(N_t)$ um ponto fixo $N^*$ satisfaz $F(N^*)=N^*$. Se $N_t=N^*+\epsilon_t$ com $\epsilon_t$ pequeno, a expansão de Taylor dá $\epsilon_{t+1}=F'(N^*)\epsilon_t+O(\epsilon_t^2)$. O multiplicador $\mu=F'(N^*)$ controla a estabilidade local: $|\mu|<1$ atrai órbitas próximas e $|\mu|>1$ as repele. Para Ricker em $N^*=K$, $F'(K)=1-r$. Portanto $K$ é localmente estável quando $|1-r|<1$, isto é $0<r<2$, neutro em $r=2$ e instável para $r>2$. É por isso que Ricker pode produzir oscilações e caos, enquanto Beverton-Holt permanece estável.

## Exemplo resolvido

Para o mapa de Beverton-Holt com $R=4$, $K=500$ e $N_0=100$, a próxima geração é $N_1=\frac{4\cdot 100}{1+3\cdot 100/500}=\frac{400}{1.6}=250$. A seguinte é $N_2=\frac{4\cdot 250}{1+3\cdot 250/500}=\frac{1000}{2.5}=400$, aproximando-se de $K=500$. Para o mapa de Ricker com $r=1$, $K=500$ e $N_0=100$, $N_1=100 e^{1(1-0.2)}=100e^{0.8}\approx 222.55$. Seu multiplicador no ponto fixo é $1-r=0$, de modo que perturbações locais em torno de $K$ desaparecem em um passo linear.

## Contraexemplo e limitações

Uma afirmação falsa comum é que todo mapa populacional discreto positivo converge para seu ponto fixo. Para Ricker com $r=3$ o multiplicador em $K$ é $1-3=-2$, cujo módulo excede um, então $K$ é instável e a órbita pode entrar em um dois-ciclo ou caos. Outro uso indevido é aplicar a fórmula logística contínua a dados de Ricker: os mapas têm mecanismos subjacentes diferentes. Por fim, calcular o multiplicador como $F(N)/N$ em vez de $F'(N)$ fornece o fator de crescimento per capita, não a derivada de estabilidade local.

### Erro comum

Os estudantes frequentemente calculam a estabilidade no ponto fixo não nulo usando a capacidade de suporte biológica $K$, mas esquecem de derivar corretamente o fator exponencial, declarando o multiplicador de Ricker como $e^r$ ou $1+r$. O valor correto é $F'(K)=1-r$. Outro erro é chamar Beverton-Holt de instável para $R$ grande; seu multiplicador em $K$ é $1/R$, que está sempre entre zero e um.

## Conceitos relacionados

Esta aula se baseia em crescimento logístico e recorrências discretas. Ela leva à duplicação de período, ao caos e à análise de estabilidade por teia de aranha.
