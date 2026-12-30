# Modelos em espaço de estados e resposta pela exponencial de matriz

Modelos em espaço de estados descrevem um sistema linear por equações de estado de primeira ordem em vez de equações diferenciais de entrada-saída de ordem superior. A exponencial de matriz propaga o estado entre as entradas e codifica os modos naturais, como decaimento e oscilação. A conversão para o domínio de Laplace fornece a função de transferência como $C(sI-A)^{-1}B+D$.

## Definição

Um modelo em espaço de estados de tempo contínuo é $\dot{x}(t)=Ax(t)+Bu(t)$, $y(t)=Cx(t)+Du(t)$ com estado $x\in\mathbb{R}^n$, entrada $u\in\mathbb{R}^m$, saída $y\in\mathbb{R}^p$ e matrizes constantes de dimensões compatíveis. Sua solução a partir do estado inicial $x(0)$ é $x(t)=e^{At}x(0)+\int_0^t e^{A(t-\tau)}Bu(\tau)\,d\tau$, em que $e^{At}=\sum_{k=0}^{\infty}A^kt^k/k!$ é a exponencial de matriz. Uma realização de tempo contínuo é assintoticamente estável quando todo autovalor de $A$ está estritamente no semiplano esquerdo aberto, e sua função de transferência é $G(s)=C(sI-A)^{-1}B+D$. Um modelo de tempo discreto tem a forma análoga $x[k+1]=A_dx[k]+B_du[k]$.

## Decaimento autônomo e exponencial de matriz escalar

Uma equação de estado escalar $\dot{x}=-ax$ com $a>0$ tem $e^{At}=e^{-at}$ e solução $x(t)=x(0)e^{-at}$. No instante $T$ o estado é reduzido pelo fator exponencial $e^{-aT}$. A mesma fórmula vale para uma matriz diagonal com entradas $-a_i$: cada estado decai independentemente com sua própria taxa, e a exponencial de matriz é a matriz diagonal das exponenciais.

## Exponencial de matriz do oscilador harmônico

Para o oscilador não amortecido $A=\begin{pmatrix}0&1\\-\omega^2&0\end{pmatrix}$, a exponencial de matriz é $e^{At}=\begin{pmatrix}\cos(\omega t)&\sin(\omega t)/\omega\\-\omega\sin(\omega t)&\cos(\omega t)\end{pmatrix}$. Com estado inicial $x(0)=[x_0,0]^T$, a posição é $x_1(t)=x_0\cos(\omega t)$ e a velocidade é $-\omega x_0\sin(\omega t)$. A energia oscila entre posição e velocidade sem decaimento porque os autovalores são puramente imaginários.

## Resposta DC em regime permanente

Quando um modelo estável é excitado por uma entrada constante $u$, a derivada se anula em regime permanente: $0=Ax_{ss}+Bu$, logo $x_{ss}=-A^{-1}Bu$ e $y_{ss}=Cx_{ss}+Du$. Para um modelo escalar $\dot{x}=-ax+bu$ com saída $y=cx$, o estado tende a $Bu/a$ e a saída a $cbu/a$. Esse é o mesmo ganho DC obtido da função de transferência avaliada em $s=0$.

## Dedução

Derive termo a termo a definição em série de $e^{At}$ para verificar $d(e^{At})/dt=Ae^{At}$ e $e^{A\cdot0}=I$. Multiplicando por $x(0)$ resolve-se a equação homogênea, e a variação dos parâmetros acrescenta a integral de convolução para a entrada. Para o oscilador, calcule as potências de $A$: $A^2=-\omega^2I$, de modo que as potências pares alternam de sinal e produzem cossenos, enquanto as potências ímpares produzem termos em seno divididos por $\omega$. Fazer $\dot{x}=0$ fornece a equação algébrica de regime permanente, e a invertibilidade de $A$ estável garante um equilíbrio constante único.

## Exemplo resolvido

Para $\dot{x}=-x$ com $x(0)=20$, o estado em $T=2$ é $20e^{-2}=20\times0.1353\approx2.71$. Para o oscilador com $\omega=2$ e $x(0)=[10,0]^T$, a primeira componente em $T=1$ é $10\cos(2)\approx10(-0.4161)=-4.16$. Para o modelo escalar $\dot{x}=-4x+2u$ com $y=5x$ e $u=3$ constante, o regime permanente é $x_{ss}=6/4=1.5$ e $y_{ss}=5(1.5)=7.50$.

## Contraexemplo

A exponencial de matriz não é calculada exponenciando cada entrada. Para a matriz nilpotente $A=\begin{pmatrix}0&1\\0&0\end{pmatrix}$, a exponencial verdadeira é $I+At=\begin{pmatrix}1&t\\0&1\end{pmatrix}$ porque $A^2=0$. Tomar a exponencial entrada a entrada trataria as entradas nulas da diagonal como um e a entrada superior como $e^t$, dando $\begin{pmatrix}1&e^t\\1&1\end{pmatrix}$ em $t=1$ ou uma matriz diferente, que não satisfaz a equação diferencial de estado.

### Erro comum

Erros comuns são exponenciar as entradas individualmente, inverter o sinal de $A$ em $C(sI-A)^{-1}B$ e aplicar condições de estabilidade de tempo contínuo a um modelo discreto. Lembre-se também de que uma matriz de passagem direta $D$ não nula contribui diretamente para a saída DC; ignorá-la torna $y_{ss}$ pequeno demais quando a entrada é não nula.

## Conceitos relacionados

Esta aula se apoia em Transformada de Laplace bilateral e regiões de convergência e Soluções por exponencial de matriz de sistemas lineares. Ela prepara Transformações de similaridade e formas canônicas controláveis, Teste de posto de controlabilidade de Kalman e Equações matriciais de Gramiano e Lyapunov para estabilidade em controle linear.
