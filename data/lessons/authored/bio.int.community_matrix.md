# Matriz jacobiana da comunidade e estabilidade ecológica local

Linearizar um modelo ecológico multiespécies em torno de um equilíbrio produz a matriz jacobiana da comunidade. Seus autovalores determinam se pequenas perturbações crescem ou decaem. Para duas espécies, o traço e o determinante decidem a estabilidade local sem calcular autovalores explicitamente: traço negativo e determinante positivo colocam ambos os autovalores no semiplano esquerdo.

## Hipóteses do modelo

Seja $\mathbf{x}(t)\in\mathbb{R}^n$ as abundâncias das espécies próximas de um equilíbrio $\mathbf{x}^*$ onde o campo vetorial $\mathbf{f}(\mathbf{x}^*)=\mathbf{0}$. Escreva $\mathbf{x}=\mathbf{x}^*+\mathbf{u}$ com $|\mathbf{u}|$ pequeno. A linearização é $\dot{\mathbf{u}}=J\mathbf{u}$ onde $J_{ij}=\partial f_i/\partial x_j$ avaliada em $\mathbf{x}^*$. Para duas espécies, $J=\begin{pmatrix}j_{11}&j_{12}\\j_{21}&j_{22}\end{pmatrix}$ tem entradas constantes se o equilíbrio é fixo. Estabilidade assintótica local significa que todo autovalor tem parte real estritamente negativa.

## Matriz jacobiana da comunidade e linearização

Para duas espécies com equações $\dot x_1=f_1(x_1,x_2)$ e $\dot x_2=f_2(x_1,x_2)$, a jacobiana no equilíbrio é $J=\begin{pmatrix}\partial f_1/\partial x_1&\partial f_1/\partial x_2\\\partial f_2/\partial x_1&\partial f_2/\partial x_2\end{pmatrix}$. Seu traço é $T=j_{11}+j_{22}$ e seu determinante é $D=j_{11}j_{22}-j_{12}j_{21}$. O polinômio característico é $\lambda^2-T\lambda+D=0$. Em um padrão de sinais ecológico comum, as entradas da diagonal são negativas ($j_{11}=-a$, $j_{22}=-d$ com $a,d>0$), representando autorregulação, enquanto as entradas fora da diagonal podem ser positivas ou negativas dependendo de a interação ser mutualística, competitiva ou predador-presa. A linearização prevê o comportamento local apenas suficientemente próximo do equilíbrio.

## Critérios de estabilidade por traço e determinante

Os autovalores de uma matriz dois por dois satisfazem $\lambda_{1,2}=\frac{T\pm\sqrt{T^2-4D}}{2}$. Se $T<0$ e $D>0$, ambos os autovalores têm parte real negativa, logo o equilíbrio é localmente assintoticamente estável. Para o nosso padrão de sinais $J=\begin{pmatrix}-a&b\\c&-d\end{pmatrix}$ com $a,b,c,d>0$, o traço é $T=-(a+d)<0$ automaticamente e o determinante é $D=ad-bc$. Portanto, a estabilidade se reduz a $ad>bc$: a autolimitação intraespecífica deve dominar o produto das intensidades de interação interespecífica. Se $D<0$, os autovalores são reais de sinais opostos, dando uma sela. Se $T>0$ e $D>0$, o equilíbrio é instável. Quando $T=0$ e $D>0$, os autovalores são imaginários puros e a linearização prevê ciclos neutros.

## Dedução

### Autovalores e taxa de decaimento dominante

Quando a estabilidade vale, o autovalor com parte real mais próxima de zero controla o decaimento mais lento das perturbações. Para $J=\begin{pmatrix}-a&b\\c&-d\end{pmatrix}$, o discriminante é $T^2-4D=(a+d)^2-4(ad-bc)=(a-d)^2+4bc>0$ quando $b,c>0$, logo os autovalores são reais e distintos. O maior autovalor é $\lambda_{1}=\frac{-(a+d)+\sqrt{(a-d)^2+4bc}}{2}$ e o menor é $\lambda_2=\frac{-(a+d)-\sqrt{(a-d)^2+4bc}}{2}$. Como $\lambda_1$ está mais próximo de zero, uma perturbação genérica decai como $e^{\lambda_1 t}$. Se $b$ ou $c$ for zero, as fórmulas ainda se aplicam e os autovalores se tornam $-a$ e $-d$. Uma comunidade com autorregulação fraca e acoplamento mutualístico forte pode ter $bc>ad$, tornando o determinante negativo e desestabilizando o equilíbrio.

## Exemplo resolvido

Tome $J=\begin{pmatrix}-6&2\\3&-8\end{pmatrix}$. O traço é $T=-6-8=-14$ e o determinante é $D=6\cdot 8-2\cdot 3=48-6=42$. Como $T<0$ e $D>0$, o equilíbrio é localmente estável. O discriminante é $T^2-4D=196-168=28$, com $\sqrt{28}\approx 5,292$. Os autovalores são $\lambda_1=(-14+5,292)/2\approx -4,354$ e $\lambda_2=(-14-5,292)/2\approx -9,646$. Uma perturbação decai assintoticamente como $e^{-4,354 t}$ na direção lenta.

## Contraexemplo e limitações

Os critérios de traço e determinante são locais e lineares: nada dizem sobre a estabilidade longe do equilíbrio nem sobre a coexistência de múltiplos equilíbrios. Se $T=0$ e $D>0$, a linearização é um centro, e os termos não lineares determinam se o equilíbrio é estável ou instável, como em Lotka-Volterra sem autolimitação. A fórmula pressupõe um campo vetorial suave e um equilíbrio hiperbólico; se um autovalor tem parte real nula, a linearização é inconclusiva. Além disso, as entradas devem ser avaliadas no equilíbrio real, não em populações arbitrárias.

### Erro comum

Os estudantes frequentemente verificam apenas que as entradas da diagonal são negativas e concluem estabilidade, ignorando o acoplamento fora da diagonal. Uma matriz com diagonal negativa ainda pode ser instável se $bc>ad$, de modo que $D<0$ e surge uma sela. Outro erro é usar o critério de traço e determinante para matrizes maiores que dois por dois; para três ou mais espécies, todos os autovalores devem ser verificados, ainda que o traço deva ser negativo e os sinais dos determinantes se alternem com a estabilidade (condições de Routh-Hurwitz).

## Conceitos relacionados

Esta aula se apoia na competição de Lotka-Volterra e na estabilidade linear. Ela leva ao limite de matrizes aleatórias de May e à instabilidade espacial de Turing.
