# Causalidade e suporte da resposta ao impulso

Causalidade significa que um sistema não pode produzir uma saída antes que a entrada que a causa chegue. Para sistemas lineares e invariantes no tempo, esse requisito físico se torna uma condição de suporte sobre a resposta ao impulso. A causalidade restringe os limites da convolução e determina se uma implementação prática em tempo real é possível.

## Definição

Um sistema é causal quando a saída no instante $t$ depende apenas dos valores de entrada $x(\tau)$ com $\tau\le t$, para todos os estados iniciais e entradas. Em particular, um sistema causal com repouso inicial nulo satisfaz $x(t)=0$ para todo $t<t_0\Rightarrow y(t)=0$ para todo $t<t_0$. Para um sistema LIT com resposta ao impulso $h$, a causalidade é equivalente a $h(t)=0$ para $t<0$ no tempo contínuo e $h[n]=0$ para $n<0$ no tempo discreto. Uma convolução causal de horizonte finito avalia os limites superiores no instante atual da saída, e não no infinito.

## Teste de suporte da resposta ao impulso

A resposta ao impulso é a saída para um impulso aplicado no instante zero. Se $h(t)$ é não nulo para algum $t<0$, um impulso em zero produz saída antes de ter sido aplicado, logo o sistema é não causal. Reciprocamente, quando $h(t)$ se anula para tempos negativos, a integral de convolução só lê valores de entrada em instantes não posteriores a $t$. Para sistemas discretos, o mesmo teste lê $h[n]=0$ para todos os inteiros negativos.

## Entradas e saídas atrasadas

Se um sistema LIT causal tem resposta ao impulso $h$ e a entrada é atrasada por $t_d$, então a saída é atrasada pela mesma quantidade. Para $h(t)=Ae^{-at}u(t)$ de primeira ordem excitada por $u(t-t_d)$, a saída em $T\ge t_d$ é $A(1-e^{-a(T-t_d)})/a$. O atraso $T-t_d$, e não o tempo absoluto $T$, entra no expoente. Para uma entrada de impulso $\delta[n-n_0]$, a saída em $n\ge n_0$ é simplesmente $h[n-n_0]$.

## Janelas finitas e somas causais

Quando $h[n]$ tem suporte em $0\le n\le L-1$ e a entrada é o degrau $x[n]=Au[n]$, a saída em $n$ soma apenas os coeficientes que enxergam uma entrada passada ou presente. O número de coeficientes ativos é $\min(n+1,L)$, logo $y[n]=A\min(n+1,L)$. A saída cresce em degraus até a janela se preencher e então permanece constante. Um filtro causal de anti-aliasing ou de suavização, portanto, não pode responder antes que sua primeira entrada chegue.

## Dedução

Escreva a saída da convolução $y(t)=\int h(\tau)x(t-\tau)\,d\tau$. A causalidade de $h$ significa $h(\tau)=0$ para $\tau<0$, então a integral vai de 0 a $\infty$ em vez de percorrer todos os números reais. Se $x(t)=0$ para $t<t_d$, então $x(t-\tau)=0$ sempre que $t-\tau<t_d$, isto é, $\tau>t-t_d$. Interseccionando isso com $\tau\ge0$, obtém-se o limite superior efetivo $t-t_d$ e, portanto, a resposta de primeira ordem atrasada.

## Exemplo resolvido

Tome o sistema causal $h(t)=5e^{-2t}u(t)$ com entrada $x(t)=u(t-2)$. Em $T=5$, a janela causal decorrida é $T-t_d=3$, logo $y(5)=5(1-e^{-6})/2=2,5(1-0,002479)\approx2,49$. Para a resposta causal discreta $h[n]=8/2^n$ para $n\ge0$ e zero caso contrário, a entrada $\delta[n-2]$ produz em $n=5$ o valor $h[5-2]=8/2^3=1,00$. Para o filtro FIR $h[n]=1$ em $0\le n\le7$ e entrada degrau $x[n]=6u[n]$, em $n=14$ a soma usa todos os oito coeficientes, resultando em $6\times8=48$.

## Contraexemplo

A resposta ao impulso $h(t)=e^{t}u(-t)$ tem suporte inteiramente em tempos negativos. Ela é não causal: um impulso em $t=0$ produz uma resposta não nula em $t<0$. Sua transformada de Laplace bilateral existe em uma região de convergência no semiplano esquerdo, o que mostra por que a região de convergência deve ser especificada junto com uma transformada quando a causalidade importa.

### Erro comum

Causalidade e estabilidade são frequentemente confundidas. Um sistema causal pode ser instável, como em $h(t)=e^{t}u(t)$, e um sistema não causal pode ser estável, como em $h(t)=e^{-|t|}$. Um segundo erro é aplicar $h[t-t_d]$ quando o deslocamento do sistema entra na variável de convolução com o sinal oposto; verifique sempre a desigualdade de suporte diretamente.

## Conceitos relacionados

Esta aula se apoia em Impulso unitário, degrau unitário e propriedade de peneiramento e em Linearidade, invariância no tempo e memória. Ela prepara Estabilidade BIBO e somabilidade absoluta e Transformada de Laplace bilateral e regiões de convergência.
