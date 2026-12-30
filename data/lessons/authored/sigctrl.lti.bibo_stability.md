# Estabilidade BIBO e somabilidade absoluta

A estabilidade entrada limitada-saída limitada pergunta se toda entrada limitada produz uma saída limitada. Para sistemas LIT, a resposta é completamente caracterizada pela integrabilidade ou somabilidade da resposta ao impulso. O limite de ganho finito resultante é a norma $L^1$ ou de soma absoluta da resposta ao impulso.

## Definição

Um sistema LIT é BIBO estável quando existe $M<\infty$ tal que $|x(t)|\le M$ para todo $t$ implica $|y(t)|\le M_y<\infty$ para todo $t$. Para um sistema LIT de tempo contínuo com resposta ao impulso $h$, a estabilidade BIBO é equivalente a $\int_{-\infty}^{\infty}|h(t)|\,dt<\infty$. Para um sistema LIT de tempo discreto, é equivalente a $\sum_{n=-\infty}^{\infty}|h[n]|<\infty$. O limite da saída é $|y(t)|\le M\int|h|$ ou $|y[n]|\le M\sum|h|$, e a integral ou soma é chamada de limite de ganho BIBO.

## Integrabilidade absoluta para sistemas contínuos

Para uma exponencial causal $h(t)=Ae^{-at}u(t)$ com $a>0$, a integral absoluta é $\int_0^{\infty}Ae^{-at}\,dt=A/a$. Esse valor finito limita a amplitude da resposta a qualquer entrada limitada. Se $a=0$, a integral diverge e o sistema causal acumula uma entrada constante em uma rampa ilimitada.

## Somabilidade absoluta para respostas geométricas

Para $h[n]=Ar^nu[n]$ com $0<r<1$, a soma absoluta é $A/(1-r)$. Para uma sequência geométrica bilateral $h[n]=Ar^{|n|}$, a soma absoluta inclui ambas as caudas e é igual a $A(1+r)/(1-r)$. Essas fórmulas concordam com o teste $L^1$ de tempo contínuo aplicado a uma exponencial amostrada somente quando a razão discreta está estritamente entre zero e um.

## Relacionando polos ao ganho de entrada limitada

Para um sistema racional causal de tempo contínuo, a estabilidade BIBO exige que todo polo esteja estritamente no semiplano esquerdo; para um sistema racional causal discreto, todo polo deve estar estritamente dentro do círculo unitário. Um polo no eixo imaginário ou no círculo unitário produz uma componente da resposta ao impulso que não decai e cuja integral ou soma absoluta diverge. A condição de polo é equivalente ao teste de integrabilidade ou somabilidade absoluta para sistemas causais.

## Dedução

Para uma entrada limitada $|x(t)|\le M$, a desigualdade de convolução fornece $|y(t)|\le M\int|h(\tau)|\,d\tau$, logo a integrabilidade absoluta é suficiente. Para a necessidade, escolha a entrada limitada $x(t)=\operatorname{sgn}(h(-t))$ em um intervalo grande além do instante de saída desejado; então $y(0)$ acumula $\int|h|$, que se torna ilimitado se a integral divergir. O argumento discreto é idêntico com uma soma. Para uma sequência geométrica causal, somar $A\sum r^n$ fornece $A/(1-r)$ quando $r<1$.

## Exemplo resolvido

Para $h(t)=6e^{-3t}u(t)$, a norma $L^1$ é $6/3=2,00$, logo uma entrada senoidal de amplitude unitária pode produzir no máximo magnitude dois na pior fase. Para $h[n]=8(0,75)^nu[n]$, a soma absoluta é $8/(1-0,75)=32$. Para $h[n]=4(0,8)^{|n|}$, a soma absoluta é $4(1+0,8)/(1-0,8)=4(1,8)/0,2=36$. Os três sistemas são BIBO estáveis.

## Contraexemplo

A resposta ao impulso causal $h(t)=u(t-1)$ é limitada pontualmente porque é igual a um após $t=1$. Ainda assim, sua integral absoluta é infinita, e uma entrada degrau unitário produz a rampa ilimitada $y(t)=\max(0,t-1)$. A limitação de $h$ por si só não implica estabilidade BIBO; a integrabilidade absoluta é o critério correto.

### Erro comum

Um erro comum é testar apenas se a resposta ao impulso permanece finita quando $t\to\infty$ ou verificar apenas um lado de uma sequência bilateral. Outro erro é declarar um sistema discreto estável em $|r|=1$; em $r=1$ a resposta ao impulso é constante e a soma absoluta diverge. Avalie sempre a integral ou soma sem os sinais ao longo de todo o suporte.

## Conceitos relacionados

Esta aula se baseia em Causalidade e suporte da resposta ao impulso e Convergência de séries de termos positivos. Ela prepara para Transformada de Laplace bilateral e regiões de convergência e Transformada Z e regiões de convergência discretas.
