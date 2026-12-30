# Diagramas de corpo livre e decomposição de forças

Resolver problemas realistas de dinâmica newtoniana depende de um hábito disciplinado: isolar mentalmente um único corpo de seus arredores, desenhar todas as forças externas que atuam diretamente sobre ele e decompor essas forças em coordenadas alinhadas com o movimento. Em uma rampa inclinada ou sob uma corda de tração em ângulo, escolher eixos paralelos e perpendiculares à superfície elimina acelerações cruzadas e revela a verdadeira força normal — que raramente é igual a $mg$ quando há inclinações ou tensões em ângulo.

## Definição

Um diagrama de corpo livre (DCL) representa um corpo escolhido de massa $m$ ($\text{kg}$) como um ponto ou contorno esquemático, junto com todas as forças externas que atuam sobre ele: peso $\mathbf{W} = m\mathbf{g}$, força normal de contato $\mathbf{N}$, tração na corda $\mathbf{T}$, atrito $\mathbf{f}$ e empurrões aplicados $\mathbf{F}_{\text{app}}$ (todas em newtons $\text{N}$). Para uma rampa rígida inclinada de um ângulo $\theta$ acima da horizontal ($0 \le \theta < \pi/2$), escolhemos $+x$ para baixo (ou para cima) da rampa, paralelo à superfície, e $+y$ perpendicular e para fora da rampa, de modo que a restrição de permanecer sobre a rampa impõe $a_y = 0$.

## Decomposição do peso em um plano inclinado

Decompor o peso vertical $\mathbf{W}$ de módulo $mg$ nas coordenadas giradas da rampa resulta em
$$W_\parallel = mg\sin\theta, \qquad W_\perp = mg\cos\theta.$$
Sem outras forças perpendiculares e sem decolagem ($a_y = 0$), a força normal exercida pela rampa é $N = mg\cos\theta$. Em uma rampa sem atrito e sem tração externa, o bloco acelera rampa abaixo com $a_\parallel = g\sin\theta$, independentemente de sua massa $m$.

## Forças de tração em ângulo e força normal modificada

Quando uma força $F$ puxa um bloco de massa $m$ ao longo de um piso horizontal formando um ângulo $\phi$ acima da horizontal, suas componentes são $F_x = F\cos\phi$ e $F_y = F\sin\phi$. O equilíbrio vertical ($a_y = 0$, desde que $F\sin\phi \le mg$) fornece
$$N = mg - F\sin\phi.$$
Puxar para cima alivia a força normal; empurrar para baixo em um ângulo $\phi$ abaixo da horizontal a aumenta para $N = mg + F\sin\phi$.

## Decomposição vetorial de múltiplas forças em duas dimensões

Para qualquer sistema plano com forças $\mathbf{F}_i$ em ângulos $\theta_i$ medidos a partir de $+x$, projetar cada vetor por meio de produtos escalares com $\hat{\mathbf{i}}$ e $\hat{\mathbf{j}}$ resulta em
$$F_{\text{net},x} = \sum_i F_i\cos\theta_i = m a_x, \qquad F_{\text{net},y} = \sum_i F_i\sin\theta_i = m a_y.$$
Quando uma placa pendurada ou um lustre é sustentado por dois cabos em ângulos $\theta_1$ e $\theta_2$ em relação ao teto horizontal, o equilíbrio horizontal $T_1\cos\theta_1 = T_2\cos\theta_2$ e o equilíbrio vertical $T_1\sin\theta_1 + T_2\sin\theta_2 = mg$ determinam ambas as trações de forma única.

## Dedução

Alinhe o vetor unitário $\hat{\mathbf{e}}_\parallel$ rampa abaixo, formando um ângulo $\theta$ abaixo do eixo horizontal $+X$, e $\hat{\mathbf{e}}_\perp$ na direção normal externa à rampa:
$$\hat{\mathbf{e}}_\parallel = \cos\theta\,\hat{\mathbf{I}} - \sin\theta\,\hat{\mathbf{J}}, \qquad \hat{\mathbf{e}}_\perp = \sin\theta\,\hat{\mathbf{I}} + \cos\theta\,\hat{\mathbf{J}}.$$
Tomando os produtos escalares com a gravidade vertical $\mathbf{W} = -mg\hat{\mathbf{J}}$, obtemos
$$W_\parallel = \mathbf{W}\cdot\hat{\mathbf{e}}_\parallel = mg\sin\theta, \qquad W_\perp = \mathbf{W}\cdot\hat{\mathbf{e}}_\perp = -mg\cos\theta.$$
Aplicando a segunda lei de Newton ao longo de $\hat{\mathbf{e}}_\perp$ com $a_\perp = 0$, obtemos $N - mg\cos\theta = 0 \implies N = mg\cos\theta$, e ao longo de $\hat{\mathbf{e}}_\parallel$ sem atrito, obtemos $mg\sin\theta = ma_\parallel \implies a_\parallel = g\sin\theta$.

## Exemplo resolvido

Um caixote de massa $m = 10\text{ kg}$ repousa sobre uma rampa sem atrito inclinada de um ângulo $\theta$ em que $\sin\theta = 3/5$ e $\cos\theta = 4/5$, com $g = 10\text{ m/s}^2$. Um guincho puxa diretamente rampa acima com tração $T = 90\text{ N}$. Determine a força normal $N$ e a aceleração do caixote rampa acima.

Tome $+x$ rampa acima e $+y$ na direção normal externa à rampa. As componentes do peso são $W_\parallel = mg\sin\theta = (10)(10)(3/5) = 60\text{ N}$ rampa abaixo e $W_\perp = mg\cos\theta = (10)(10)(4/5) = 80\text{ N}$ contra a rampa. Como $a_y = 0$, $N = W_\perp = 80\text{ N}$. Ao longo de $+x$:
$$F_{\text{net},x} = T - W_\parallel = 90 - 60 = 30\text{ N} \implies a_x = \frac{30\text{ N}}{10\text{ kg}} = 3\text{ m/s}^2.$$
Verificação dimensional: $\text{N}/\text{kg} = \text{m/s}^2$.

## Casos limites e validade

Quando $\theta \to 0$ (solo plano), $\sin\theta \to 0$ e $\cos\theta \to 1$, recuperando $N = mg$ e $a_\parallel = 0$. Quando $\theta \to \pi/2$ (parede vertical), $N \to 0$ e $a_\parallel \to g$ (queda livre). Para uma tração em ângulo para cima sobre solo nivelado, a fórmula $N = mg - F\sin\phi$ vale apenas enquanto $F\sin\phi \le mg$; se $F\sin\phi > mg$, o bloco decola do piso ($N = 0$) e adquire aceleração para cima $a_y = (F\sin\phi - mg)/m$.

### Erro comum

Os estudantes costumam supor que $N = mg$ em qualquer superfície, esquecendo que em uma rampa $N = mg\cos\theta$ e sob uma tração em ângulo $N = mg - F\sin\phi$. Outro erro frequente é trocar $\sin\theta$ e $\cos\theta$ em uma rampa; verifique sempre o limite $\theta \to 0$, em que a componente rampa abaixo deve se anular ($\sin 0 = 0$) e a força normal deve ser igual a $mg$ ($\cos 0 = 1$).

## Conceitos relacionados

Esta aula se baseia na segunda lei de Newton e equação do movimento e no Produto escalar de dois vetores. Ela prepara diretamente Atrito seco estático e cinético, Máquinas de Atwood e dinâmica com vínculos, Equilíbrio estático de conjuntos rígidos e Vetor de tração e tensor de tensões de Cauchy.
