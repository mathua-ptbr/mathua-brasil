# Relatividade especial e transformações de Lorentz

As equações de Maxwell previam que a luz viaja no vácuo a uma velocidade universal $c$, independentemente da rapidez com que a fonte ou o observador se move — o que rompeu com a adição galileana de velocidades e com o tempo newtoniano absoluto. Albert Einstein resolveu o paradoxo em 1905 com dois postulados: as leis físicas assumem a mesma forma em todo referencial inercial e $c$ é invariante para todo observador inercial. Desses dois princípios emergem as transformações de Lorentz, a dilatação do tempo, a contração do comprimento, a adição relativística de velocidades e o intervalo espaço-tempo invariante.

## Definição

Seja o referencial inercial $S'$ movendo-se com velocidade constante $v$ ($|v| < c$) ao longo do eixo $+x$ em relação ao referencial inercial $S$, com origens coincidindo em $t = t' = 0$. Defina a velocidade adimensional $\beta = v/c$ ($|\beta| < 1$) e o fator de Lorentz $\gamma = 1/\sqrt{1 - \beta^2} \ge 1$ (adimensional). Na configuração padrão (com $c \approx 3,0 \times 10^8\text{ m/s}$ ou unidades naturais $c = 1$), a transformação de Lorentz entre as coordenadas do evento $(ct, x, y, z)$ em $S$ e $(ct', x', y', z')$ em $S'$ é
$$x' = \gamma(x - v t), \qquad t' = \gamma\left(t - \frac{v x}{c^2}\right), \qquad y' = y, \qquad z' = z.$$

## Dilatação do tempo, contração do comprimento e intervalos espaço-tempo

Um relógio em repouso em $S'$ marca o tempo próprio $\Delta\tau = \Delta t'$ em uma única posição ($\Delta x' = 0$); o referencial $S$ mede um tempo dilatado maior $\Delta t = \gamma\Delta\tau$. Uma haste de comprimento próprio em repouso $L_0$ alinhada ao longo do movimento em $S'$ tem comprimento simultâneo contraído $L = L_0/\gamma$ em $S$. Todo observador inercial concorda de forma idêntica sobre o intervalo espaço-tempo de Minkowski:
$$(\Delta s)^2 = (c\Delta t)^2 - (\Delta x)^2 - (\Delta y)^2 - (\Delta z)^2 = (c\Delta t')^2 - (\Delta x')^2 - (\Delta y')^2 - (\Delta z')^2.$$

## Boosts de coordenadas de Lorentz e relatividade da simultaneidade

Dois eventos que ocorrem simultaneamente em $S$ ($\Delta t = 0$) com separação $\Delta x \neq 0$ NÃO são simultâneos em $S'$: $\Delta t' = -\gamma v\Delta x / c^2$. A transformação inversa de $S'$ de volta para $S$ simplesmente substitui $v$ por $-v$: $x = \gamma(x' + v t')$, $t = \gamma(t' + v x'/c^2)$.

## Adição relativística de velocidades

Diferenciando as equações do boost de Lorentz, obtém-se a lei de composição de velocidades colineares de Einstein, que relaciona a velocidade $u'$ em $S'$ com a velocidade $u$ em $S$:
$$u = \frac{u' + v}{1 + u'v/c^2}, \qquad u' = \frac{u - v}{1 - uv/c^2}.$$
Mesmo se $u' = 0,8c$ e $v = 0,8c$, $u = 1,6c / 1,64 \approx 0,976c < c$ e, fazendo $u' = c$, obtém-se $u = c$ identicamente.

## Dedução

Exija linearidade, coincidência das origens e invariância do cone de luz $(ct')^2 - x'^2 = (ct)^2 - x^2$ para um boost ao longo de $x$, em que $x' = 0$ acompanha $x = vt$. Escreva $x' = \gamma(x - vt)$ e $ct' = A ct + B x$. Substituindo em $(ct')^2 - x'^2 = (ct)^2 - x^2$ e igualando os coeficientes de $c^2 t^2$, $x^2$ e $ctx$, obtém-se $A^2 - \gamma^2\beta^2 = 1$, $\gamma^2 - B^2 = 1$ e $AB + \gamma^2\beta = 0$. Resolvendo, obtém-se $A = \gamma = (1 - \beta^2)^{-1/2}$ e $B = -\gamma\beta$, provando que $ct' = \gamma(ct - \beta x)$ e $x' = \gamma(x - \beta ct)$. Dividindo $dx = \gamma(dx' + v\,dt')$ por $dt = \gamma(dt' + (v/c^2)dx')$, obtém-se imediatamente $u = (u' + v)/(1 + u'v/c^2)$.

## Exemplo resolvido

Um múon instável é produzido na alta atmosfera e viaja para baixo com velocidade $v = 0,8c$ ($\beta = 4/5$) com tempo de vida próprio em repouso $\Delta\tau = 2,2\,\mu\text{s}$ ($2,2 \times 10^{-6}\text{ s}$). Encontre $\gamma$, o tempo de vida dilatado no laboratório $\Delta t$, a distância percorrida no laboratório e a distância contraída medida no próprio referencial de repouso do múon (use $c = 3 \times 10^8\text{ m/s}$).

Calcule o fator de Lorentz: $\gamma = 1/\sqrt{1 - (4/5)^2} = 1/\sqrt{9/25} = 5/3 \approx 1,67$. O tempo de vida dilatado no laboratório é $\Delta t = \gamma\Delta\tau = (5/3)(2,2\,\mu\text{s}) \approx 3,67\,\mu\text{s}$. A distância percorrida no laboratório é $d_{\text{lab}} = v\Delta t = (0,8 \times 3 \times 10^8)(3,6667 \times 10^{-6}) = 880\text{ m}$. No referencial do múon, essa camada de atmosfera sofre contração de comprimento para $d' = d_{\text{lab}}/\gamma = 880 / (5/3) = 528\text{ m}$, coincidindo com $v\Delta\tau = (2,4 \times 10^8)(2,2 \times 10^{-6}) = 528\text{ m}$!

## Casos limites e validade

Quando $\beta = v/c \to 0$, $\gamma = 1 + \frac{1}{2}\beta^2 + O(\beta^4) \to 1$, recuperando a relatividade galileana $x' = x - vt$, $t' = t$ e $u = u' + v$. Quando $\beta \to 1^-$, $\gamma \to \infty$, a dilatação do tempo diverge e o comprimento se contrai a zero. A relatividade especial vale estritamente no espaço-tempo de Minkowski plano (referenciais inerciais sem curvatura gravitacional forte); observadores acelerados ou gravidade forte exigem a relatividade geral.

### Erro comum

Os estudantes frequentemente multiplicam em vez de dividir por $\gamma$ na contração do comprimento, ou invertem $\Delta\tau$ e $\Delta t$ na dilatação do tempo. Ancore ambas as regras com uma verificação: o tempo próprio $\Delta\tau$ é sempre o MENOR tempo entre dois eventos do tipo tempo (medido pelo único relógio presente em ambos), enquanto o comprimento próprio $L_0$ é sempre o MAIOR comprimento (medido no referencial de repouso da haste).

## Conceitos relacionados

Esta aula se baseia em velocidade relativa galileana e referenciais e em multiplicação de matrizes. Ela prepara para Energia relativística e quadrimomento, Equações de Maxwell covariantes e invariantes de campo e Estrutura do grupo de Lorentz e recobrimento SL(2,C).
