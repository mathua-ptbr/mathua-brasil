# Reação-difusão de duas espécies e padrões de Turing

Alan Turing mostrou que dois produtos químicos que reagem e se difundem podem formar espontaneamente padrões espaciais a partir de um estado inicial quase uniforme. O estado estacionário uniforme é estável sem difusão, mas a difusão pode desestabilizar certos modos espaciais quando o inibidor se difunde mais rápido que o ativador. A análise de estabilidade linear em torno do equilíbrio homogêneo fornece condições sobre o jacobiano da reação e a razão de difusividade.

## Hipóteses do modelo

Sejam $u(x,t)$ e $v(x,t)$ duas concentrações químicas em um domínio unidimensional ou periódico. Elas satisfazem $\partial_t u=f(u,v)+D_u\partial_{xx}u$ e $\partial_t v=g(u,v)+D_v\partial_{xx}v$ com difusividades pseudo-constantes $D_u,D_v>0$. O estado estacionário homogêneo $(u^*,v^*)$ resolve $f(u^*,v^*)=g(u^*,v^*)=0$. Seja $J=\begin{pmatrix}a&-b\\c&-d\end{pmatrix}$ o jacobiano da reação em $(u^*,v^*)$ com $a,b,c,d>0$ no regime ativador-inibidor, onde $a=f_u>0$ é a autoamplificação do ativador e $-d=g_v<0$ é o autamortecimento do inibidor. A análise de perturbação linear assume amplitudes pequenas, coeficientes constantes e ausência de fronteiras que quebrem a simetria de translação.

## Dedução

### Linearização da reação-difusão de duas espécies

Escreva $u=u^*+\tilde u$ e $v=v^*+\tilde v$ com perturbações pequenas. Os termos de reação se linearizam para $J(\tilde u,\tilde v)^T$, e a difusão acrescenta termos $\partial_{xx}$. Procure modos de Fourier $(\tilde u,\tilde v)^T=e^{\sigma t+ikx}(U,V)$ com número de onda $k$ e taxa de crescimento $\sigma(k)$. Como $\partial_{xx}$ introduz um fator $-k^2$, a matriz do modo é $J-k^2D=\begin{pmatrix}a-D_u k^2&-b\\c&-d-D_v k^2\end{pmatrix}$. A taxa de crescimento $\sigma$ satisfaz $\sigma^2-\operatorname{tr}(J-k^2D)\sigma+\det(J-k^2D)=0$. Sem difusão $k=0$, o estado estacionário uniforme é estável se o traço da reação $\operatorname{tr}J=a-d<0$ e o determinante da reação $\Delta=\det J=-ad+bc=bc-ad>0$. Assim, as condições de estabilidade estática exigem $a<d$ e $bc>ad$.

## Condições de instabilidade de Turing

Com difusão, o traço da matriz do modo é $\operatorname{tr}J-(D_u+D_v)k^2<0$ sempre que o traço da reação é negativo, pois acrescentar difusão torna o traço mais negativo. Portanto, um modo espacial só pode crescer se seu determinante se tornar negativo: $\det(J-k^2D)=(a-D_u k^2)(-d-D_vk^2)+bc<0$. Expandindo em $y=k^2\ge 0$, obtém-se $\det(J-k^2D)=D_uD_v y^2+(dD_u-aD_v)y+\Delta$. Esse quadrático em $y$ deve ficar abaixo de zero para algum $y>0$. Seu mínimo ocorre em $y^*=\frac{aD_v-dD_u}{2D_uD_v}$, que é positivo apenas quando $aD_v>dD_u$. O valor mínimo é $\Delta-\frac{(aD_v-dD_u)^2}{4D_uD_v}$. Portanto, a instabilidade de Turing exige $aD_v-dD_u>2\sqrt{D_uD_v\Delta}$, ou equivalentemente $aD_v-dD_u-2\sqrt{D_uD_v\Delta}>0$. A expressão $aD_v-dD_u-2\sqrt{D_uD_v\Delta}$ é chamada de margem de instabilidade de Turing; margem positiva significa que pelo menos um número de onda cresce.

## Razão de difusividade crítica e padrões

Defina $r=D_v/D_u$ e exija $a r-d>2\sqrt{r\Delta}$ para a instabilidade. Escreva $s=\sqrt{r}>0$, obtendo $as^2-2\sqrt{\Delta}s-d>0$. A raiz positiva da igualdade é $s_c=\frac{\sqrt{\Delta}+\sqrt{\Delta+ad}}{a}$, de modo que a razão de difusividade crítica é $r_c=s_c^2$. Para $r>r_c$ o estado uniforme pode ser desestabilizado pela difusão; para $r<r_c$ ele permanece estável. Na faixa instável, uma banda de números de onda em torno de $k^2=y^*$ cresce mais rapidamente, produzindo um padrão com comprimento de onda da ordem de $1/k$. Qual padrão é selecionado depende das condições de contorno, dos termos não lineares e do ruído inicial. A exigência $D_v>D_u$ tipicamente significa que o inibidor deve se difundir mais rápido que o ativador, para que a ativação local não seja imediatamente suprimida pela inibição local.

## Exemplo resolvido

Tome $a=2$, $d=3$, $b=4$, $c=2$, $D_u=1$ e $D_v=10$. Então $\Delta=bc-ad=4\cdot 2-2\cdot 3=8-6=2>0$, e $a-d=2-3=-1<0$, logo o estado estacionário da reação é estável sem difusão. A margem de Turing é $aD_v-dD_u-2\sqrt{D_uD_v\Delta}=2\cdot 10-3\cdot 1-2\sqrt{1\cdot 10\cdot 2}=20-3-2\sqrt{20}\approx 17-8{,}944=8{,}056>0$, portanto a difusão desestabiliza pelo menos um modo. A razão crítica é $s_c=(\sqrt{2}+\sqrt{2+2\cdot 3})/2=(\sqrt{2}+\sqrt{8})/2=(1{,}414+2{,}828)/2=2{,}121$, resultando em $r_c=s_c^2\approx 4{,}50$. A razão escolhida $D_v/D_u=10$ excede 4,50 e está no regime instável.

## Contraexemplo e limitações

A instabilidade de Turing é uma previsão linear do surgimento de padrões; ela não garante um estado estacionário espacialmente padronizado estável, pois os termos não lineares podem saturar em listras, manchas, modos mistos ou caos espaço-temporal. Ela exige pelo menos duas espécies que se difundem com difusividades desiguais; uma equação de reação-difusão escalar de uma única espécie não pode produzir um padrão não uniforme estável sob essas condições. A convenção de sinais do jacobiano importa: se os sinais fora da diagonal forem alterados para cooperativos em vez de ativador-inibidor, a fórmula $bc-ad$ deve ser recalculada a partir do determinante real. Em domínios limitados, apenas números de onda discretos compatíveis com as condições de contorno podem crescer, de modo que a banda contínua deve se sobrepor a um modo permitido. Por fim, a condição $bc>ad$ pressupõe que o equilíbrio da reação é estável sem difusão; aplicar as fórmulas de Turing a um jacobiano de reação já instável é inválido.

### Erro comum

Os estudantes frequentemente pensam que os padrões de Turing exigem uma reação oscilatória com autovalores complexos. O mecanismo aqui é uma instabilidade estacionária induzida pela difusão, com traço da reação real negativo e determinante positivo; oscilações são um mecanismo diferente. Outro erro é inverter a desigualdade de difusividade e afirmar que o ativador deve se difundir mais rápido; geralmente $D_v>D_u$ com $v$ sendo o inibidor. Por fim, podem calcular $\Delta=ad-bc$ com o sinal errado para $J=\begin{pmatrix}a&-b\\c&-d\end{pmatrix}$; o determinante é $-ad+bc=bc-ad$.

## Conceitos relacionados

Esta aula se baseia na difusão de Fisher-KPP e na estabilidade do jacobiano de comunidade. Ela se conecta à morfogênese, à ecologia espacial e à formação não linear de padrões.
