# Momento de inércia e teorema dos eixos paralelos

Um aro metálico oco e um cilindro de madeira maciço de mesma massa e mesmo raio respondem de maneira muito diferente ao mesmo torque: o aro é duas vezes mais difícil de girar porque toda a sua massa está na borda externa, e não perto do eixo. O momento de inércia quantifica essa resistência à rotação ponderando cada elemento de massa pelo quadrado de sua distância perpendicular ao eixo de rotação. Calcular momentos para conjuntos discretos, sólidos contínuos padrão e pivôs deslocados por meio do teorema dos eixos paralelos de Steiner abre caminho para a dinâmica do corpo rígido.

## Definição

Para um corpo rígido girando em torno de um eixo fixo, o momento de inércia ($\text{kg}\cdot\text{m}^2$, dimensão $[M][L]^2$) é
$$I = \sum_{i=1}^{N} m_i r_{\perp,i}^2 \quad (\text{discreto}), \qquad I = \int_V r_\perp^2\,\rho(\mathbf{r})\,dV \quad (\text{contínuo}),$$
onde $r_\perp \ge 0$ ($\text{m}$) é a distância perpendicular do elemento de massa $dm$ ($\text{kg}$) ao eixo de rotação. A energia cinética de rotação em torno de um eixo fixo com velocidade angular $\omega$ ($\text{rad/s}$) é $K_{\text{rot}} = \frac{1}{2}I\omega^2$ ($\text{J}$), e o momento angular ao longo do eixo é $L = I\omega$.

## Conjuntos discretos e sólidos padrão

Os momentos de inércia padrão em relação a um eixo de simetria que passa pelo centro de massa de massa $M$ são: anel fino ou casca cilíndrica $I = MR^2$; disco ou cilindro maciço uniforme $I = \frac{1}{2}MR^2$; esfera maciça $I = \frac{2}{5}MR^2$; casca esférica oca $I = \frac{2}{3}MR^2$; haste fina uniforme de comprimento $L$ perpendicular passando pelo seu centro $I = \frac{1}{12}ML^2$ (e passando por uma extremidade $I = \frac{1}{3}ML^2$). Pela linearidade da integração, os momentos de corpos compostos em relação ao mesmo eixo simplesmente se somam.

## Teorema dos eixos paralelos (teorema de Steiner)

Se $I_{\text{cm}}$ é o momento de inércia em relação a um eixo que passa pelo centro de massa, então o momento de inércia em relação a qualquer eixo paralelo deslocado de uma distância perpendicular $d$ ($\text{m}$) é
$$I = I_{\text{cm}} + M d^2.$$
Como $Md^2 \ge 0$, o eixo que passa pelo centro de massa sempre fornece o menor momento de inércia entre todos os eixos paralelos.

## Teorema dos eixos perpendiculares para lâminas planas

Para qualquer placa fina e plana (lâmina) contida inteiramente no plano $xy$ ($z = 0$), o momento de inércia em relação ao eixo $z$ perpendicular é igual à soma dos momentos em relação a dois eixos ortogonais contidos no plano que se encontram na mesma origem:
<!-- verify: subscripted moments I_x, I_y and I_z collapse to one symbol in the scalar parser; perpendicular-axis theorem holds for planar laminas -->
$$I_z = I_x + I_y.$$

## Dedução

Alinhe o eixo $z$ com um eixo paralelo deslocado de $(d, 0)$ em relação ao centro de massa (de modo que $x_i = x_i' + d$ e $y_i = y_i'$, onde $\sum m_i x_i' = 0$):
$$I = \sum_i m_i[(x_i' + d)^2 + (y_i')^2] = \sum_i m_i(x_i'^2 + y_i'^2) + 2d\sum_i m_i x_i' + d^2\sum_i m_i.$$
O termo cruzado se anula identicamente pela definição do centro de massa, restando $I = I_{\text{cm}} + M d^2$. Para uma haste uniforme ao longo de $[-L/2, L/2]$ com densidade $\lambda = M/L$, $I_{\text{cm}} = \int_{-L/2}^{L/2} x^2(M/L)\,dx = \frac{1}{12}ML^2$ e deslocando de $d = L/2$ até uma extremidade obtém-se $I_{\text{end}} = \frac{1}{12}ML^2 + M(L/2)^2 = \frac{1}{3}ML^2$.

## Exemplo resolvido

Um disco maciço uniforme de massa $M = 6\text{ kg}$ e raio $R = 0.5\text{ m}$ está montado em um pino localizado em sua borda externa ($d = R = 0.5\text{ m}$) paralelo ao seu eixo de simetria. Determine o momento de inércia em relação ao pino na borda e a energia cinética de rotação quando $\omega = 4\text{ rad/s}$.

Em relação ao seu centro, $I_{\text{cm}} = \frac{1}{2}MR^2 = \frac{1}{2}(6)(0.5)^2 = 0.75\text{ kg}\cdot\text{m}^2$. Pelo teorema dos eixos paralelos com $d = 0.5\text{ m}$:
$$I_{\text{rim}} = I_{\text{cm}} + M d^2 = 0.75 + 6(0.5)^2 = 0.75 + 1.50 = 2.25\text{ kg}\cdot\text{m}^2 = \frac{3}{2}MR^2.$$
Com $\omega = 4\text{ rad/s}$, $K_{\text{rot}} = \frac{1}{2}I_{\text{rim}}\omega^2 = \frac{1}{2}(2.25)(16) = 18\text{ J}$. Verificação dimensional: $(\text{kg}\cdot\text{m}^2)(\text{s}^{-2}) = \text{J}$.

## Casos limites e validade

Quando $d \to 0$, $I \to I_{\text{cm}}$ suavemente. Quando $d \gg R$, $I \approx Md^2$, de modo que um corpo rígido distante se comporta como uma massa pontual em seu centro de massa. O teorema dos eixos perpendiculares $I_z = I_x + I_y$ vale estritamente para lâminas planas de espessura nula e falha para sólidos tridimensionais como esferas ou cilindros espessos.

### Erro comum

Os estudantes frequentemente aplicam $I_2 = I_1 + M d^2$ diretamente entre dois eixos que não passam pelo centro de massa (por exemplo, deslocando de uma extremidade de uma haste para um ponto a $L/4$ de distância). O teorema de Steiner sempre exige $I_{\text{cm}}$ no lado direito; para deslocar entre dois eixos que não passam pelo centro de massa, primeiro subtraia $Md_1^2$ para chegar a $I_{\text{cm}}$ e depois some $Md_2^2$.

## Conceitos relacionados

Esta aula se baseia em Torque e momento angular de uma partícula e Integrais triplas sobre uma caixa. Ela prepara para Rotação de corpo rígido e rolamento sem deslizamento e Tensor de inércia e eixos principais.
