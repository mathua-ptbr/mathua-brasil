# Integrais de convolução em tempo contínuo

A convolução em tempo contínuo integra uma entrada contra uma resposta ao impulso do sistema invertida e deslocada. É a contraparte contínua da soma de convolução discreta e a base para a análise de sistemas LIT no domínio da frequência. As verificações de suporte por partes são importantes porque os limites de integração se deslocam com o tempo de saída.

## Definição

Para sinais em tempo contínuo $x$ e $h$, a integral de convolução é $y(t)=(x*h)(t)=\int_{-\infty}^{\infty}x(\tau)h(t-\tau)\,d\tau$, definida quando a integral converge absolutamente para o $t$ de interesse. Se ambos os sinais são causais, o limite inferior se torna zero e o limite superior é $t$. Para sinais absolutamente integráveis, a operação é comutativa e associativa. Um sistema causal tem resposta ao impulso com suporte em $t\ge0$.

## Convolução de pulsos retangulares

Seja $x(t)=A$ em $[0,L]$ e $h(t)=B$ em $[0,K]$, ambos nulos fora desses intervalos. Para um tempo de saída fixo $t$, o integrando é não nulo quando $0\le\tau\le L$ e $0\le t-\tau\le K$. O intervalo de sobreposição é $[\max(0,t-K),\min(L,t)]$ e seu comprimento multiplica $AB$. O resultado cresce linearmente, atinge um patamar de altura $AB\min(L,K)$ e depois decresce linearmente de volta a zero.

## Convolução com uma exponencial e um degrau

Para $x(t)=Ae^{-at}u(t)$ com $a>0$ e $h(t)=Bu(t)$, a causalidade limita a integral a $0\le\tau\le t$ para $t\ge0$. O resultado é $y(t)=AB\int_0^t e^{-a\tau}\,d\tau=AB(1-e^{-at})/a$ para $t\ge0$, e zero para $t<0$. Quando $t\to\infty$, isso se aproxima do valor finito $AB/a$.

## Dois núcleos exponenciais e taxas distintas

Para $x(t)=Ae^{-at}u(t)$ e $h(t)=Be^{-bt}u(t)$ com $a\neq b$, a integral causal resulta em $y(t)=AB(e^{-at}-e^{-bt})/(b-a)$ para $t\ge0$. O denominador é a diferença das duas taxas de decaimento. Quando $b\to a$, essa expressão assume o limite de polo repetido $ABte^{-at}$ em vez de divergir.

## Dedução

A convolução substitui a entrada por uma soma contínua de impulsos deslocados; a resposta a um impulso em $\tau$ é $h(t-\tau)$, ponderada por $x(\tau)\,d\tau$. Para duas funções causais, o intervalo de integração se reduz a $[0,t]$. Para exponenciais distintas, coloque em evidência a exponencial mais lenta e integre a exponencial restante em $[0,t]$, depois combine os dois termos resultantes sobre o denominador comum $b-a$. Para retângulos, escrever diretamente as desigualdades de suporte para $\tau$ fornece o comprimento de sobreposição móvel.

## Exemplo resolvido

Seja $x(t)=2$ em $[0,4]$ e $h(t)=3$ em $[0,2]$. Em $t=5$, a sobreposição exige $\tau\in[0,4]$ e $5-\tau\in[0,2]$, logo $\tau\in[3,4]$. O comprimento é um, portanto $y(5)=2\times3\times1=6$. Para $x(t)=4e^{-2t}u(t)$ e $h(t)=5u(t)$, em $t=3$ a integral é $20(1-e^{-6})/2=10(1-e^{-6})\approx9,98$. Para $x(t)=6e^{-t}u(t)$ e $h(t)=4e^{-3t}u(t)$ em $t=2$, $y(2)=24(e^{-2}-e^{-6})/(3-1)=12(e^{-2}-e^{-6})\approx1,59$.

## Contraexemplo

Aplicar a fórmula de taxas distintas a taxas iguais $a=b$ dividiria por $b-a=0$. Para $x(t)=e^{-t}u(t)$ e $h(t)=e^{-t}u(t)$, a convolução verdadeira é $\int_0^t e^{-\tau}e^{-(t-\tau)}\,d\tau=te^{-t}$, que é finita para todo $t\ge0$ e contém o fator polinomial $t$. A fórmula singular é inválida nesse caso.

### Erro comum

Os estudantes frequentemente esquecem que os limites de integração dependem de $t$, ou abandonam a condição de suporte causal e integram sobre todo $\tau$ real. Para uma convolução causal, o limite superior é $t$, não infinito, e para $t<0$ a saída é zero. Outro erro é inverter o sinal em $t-\tau$ e integrar de $t$ até zero sem corrigir os limites.

## Conceitos relacionados

Esta aula se baseia em Somas de convolução em tempo discreto e Integrais definidas e área. Ela prepara para Exponenciais complexas como autofunções de sistemas LIT e Transformada de Fourier em tempo contínuo e dualidade.
