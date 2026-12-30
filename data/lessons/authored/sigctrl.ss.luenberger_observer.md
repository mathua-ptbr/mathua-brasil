# Observadores de estado de Luenberger e erro de estimação

Um observador de Luenberger estima o estado interno combinando um modelo da planta com uma correção proporcional ao erro de predição da saída. O erro de estimação obedece a uma equação linear autônoma cujos autovalores são posicionados pelo ganho do observador. O projeto do observador é dual ao posicionamento de polos por realimentação de estado e requer observabilidade da planta.

## Definição

Para uma planta $\dot{x}=Ax+Bu$, $y=Cx$, um observador de Luenberger de ordem completa é $\dot{\hat{x}}=A\hat{x}+Bu+L(y-C\hat{x})=(A-LC)\hat{x}+Bu+Ly$. Defina o erro de estimação $e=x-\hat{x}$. Subtraindo a equação do observador da equação da planta, obtém-se $\dot{e}=(A-LC)e$. O observador é estável quando todos os autovalores de $A-LC$ estão no semiplano esquerdo aberto, e esses autovalores podem ser posicionados arbitrariamente se e somente se $(A,C)$ for observável. Para o caso escalar $\dot{x}=-ax+bu$ e $y=cx$, posicionar o polo do erro em $-p$ requer $l=(p-a)/c$. Para o par companheiro $A=\begin{pmatrix}0&1\\-a_0&-a_1\end{pmatrix}$ e $C=[1,0]$ com $L=[l_1,l_2]^T$, os polos desejados do erro $-p_1,-p_2$ fornecem $l_1=p_1+p_2-a_1$ e $l_2=p_1p_2-a_0-l_1a_1$.

## Dinâmica do erro e ganho escalar do observador

Subtrair $\dot{\hat{x}}$ de $\dot{x}$ cancela o termo de entrada conhecido $Bu$ e deixa $\dot{e}=Ae-LC e=(A-LC)e$. No caso escalar, a taxa do erro é $-(a+lc)$. Exigir o polo do erro em $s=-p$ dá $a+lc=p$ e, portanto, $l=(p-a)/c$. Um ganho positivo do observador faz a estimativa convergir para o estado verdadeiro exponencialmente quando $p>0$, e o ganho de correção fica limitado pelo ruído de medição quando é tomado muito grande.

## Decaimento do erro de estimação

Com dinâmica do erro estável, o erro de estimação decai como $e(t)=e^{-\lambda t}e(0)$ no caso escalar com $\lambda=a+lc>0$. No instante $T$, seu módulo é $|e(0)|e^{-\lambda T}$. A constante de tempo de convergência é $1/\lambda$; dobrar a taxa de decaimento reduz aproximadamente à metade o tempo para atingir uma dada fração do erro. Um observador mais rápido acompanha o estado mais cedo, mas transmite mais ruído de medição para a estimativa.

## Casamento do ganho do observador companheiro

Para $A=\begin{pmatrix}0&1\\-a_0&-a_1\end{pmatrix}$, $C=[1,0]$ e $L=[l_1,l_2]^T$, a matriz $A-LC$ é $\begin{pmatrix}-l_1&1\\-a_0-l_2&-a_1\end{pmatrix}$. Seu polinômio característico é $s^2+(a_1+l_1)s+l_1a_1+a_0+l_2$. Igualando a $(s+p_1)(s+p_2)=s^2+(p_1+p_2)s+p_1p_2$, obtém-se $l_1=p_1+p_2-a_1$ e, em seguida, $l_2=p_1p_2-a_0-l_1a_1$. Observe que $l_1$ influencia o segundo ganho por meio do termo cruzado $l_1a_1$.

## Dedução

A dinâmica do erro do observador segue por linearidade: $\dot{e}=(A-LC)e$ sem termo de entrada. Tomando transformadas de Laplace ou determinantes, obtém-se o polinômio característico do erro $\det(sI-(A-LC))$. Na forma escalar, este é $s+(a+lc)$, o que fornece a equação de posicionamento. Para o par companheiro, substituindo $A$, $C$ e $L$ em $A-LC$, obtém-se a matriz acima; expandindo seu determinante, obtém-se o polinômio cujos coeficientes se igualam aos valores desejados. Este é o dual do posicionamento de polos do controlador com a substituição $A\to A^T$, $B\to C^T$ e $K\to L^T$.

## Exemplo resolvido

Para a planta escalar $\dot{x}=-3x+bu$ com medição $y=2x$, posicionar o polo do erro do observador em $s=-9$ requer $3+2l=9$, logo $l=(9-3)/2=3,00$. Se o erro de estimação inicial tem módulo 20 e taxa de decaimento 2 por segundo, então em $T=2$ s o módulo do erro é $20e^{-4}\approx0,37$. Para a planta companheira com $a_0=2$, $a_1=1$ e polos desejados do observador em $-3$ e $-5$, $l_1=3+5-1=7$ e $l_2=3\times5-2-7\times1=15-2-7=6$.

## Contraexemplo

Um modo não observável não pode ser deslocado por um ganho de observador. Seja $A=\operatorname{diag}(-1,-2)$, $C=[1,0]$ e qualquer $L=[l_1,l_2]^T$. Então $A-LC=\begin{pmatrix}-1-l_1&0\\-l_2&-2\end{pmatrix}$, que permanece triangular com entrada diagonal $-2$ independente de $L$. O polo do erro de estimação em $-2$ nunca se move, de modo que escolher $l_1$ para fazer o primeiro erro decair rapidamente deixa o erro do segundo estado decaindo à sua taxa lenta fixa.

### Erro comum

Erros frequentes incluem escrever a atualização do observador com $A+LC$ em vez de $A-LC$, o que transforma a correção por realimentação negativa em realimentação positiva, e esquecer os produtos $CA$ na verificação de observabilidade. Outro erro é escolher polos do observador muito mais rápidos que os polos do controlador sem considerar a amplificação do ruído de medição e os grandes picos transitórios quando a estimativa é inicializada incorretamente.

## Conceitos relacionados

Esta aula se apoia em Teste de posto de observabilidade e dualidade e em Realimentação de estado e posicionamento de polos de Ackermann. Ela prepara para Realimentação de saída e o princípio da separação e para Filtragem de Kalman-Bucy, LQG e robustez H-infinito.
