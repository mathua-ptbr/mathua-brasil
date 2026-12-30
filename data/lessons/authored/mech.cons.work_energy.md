# Trabalho mecânico e o teorema do trabalho e da energia

Acompanhar forças ao longo de trajetórias curvas e velocidades variáveis costuma levar a equações diferenciais emaranhadas, mas perguntar quanta energia uma força transfere ao longo de um deslocamento leva diretamente à velocidade final. O trabalho mecânico mede a componente acumulada da força que atua ao longo da trajetória de uma partícula, e o teorema do trabalho e da energia demonstra que o trabalho resultante realizado por todas as forças é igual à variação exata da energia cinética da partícula. Essa lei integral escalar se aplica tanto a forças conservativas quanto a dissipativas, em qualquer referencial inercial, para corpos newtonianos de massa constante.

## Definição

Para uma partícula de massa $m > 0$ ($\text{kg}$) que se move ao longo da trajetória $C$ de $\mathbf{r}_1$ até $\mathbf{r}_2$ sob a ação de uma força $\mathbf{F}(\mathbf{r})$ ($\text{N}$), o trabalho mecânico ($\text{J} = \text{N}\cdot\text{m} = \text{kg}\cdot\text{m}^2/\text{s}^2$, dimensão $[M][L]^2[T]^{-2}$) é $W = \int_C \mathbf{F}\cdot d\mathbf{r}$. A energia cinética é $K = \frac{1}{2}m v^2 \ge 0$ ($\text{J}$). O trabalho é positivo quando $\mathbf{F}$ tem componente ao longo de $d\mathbf{r}$, negativo quando se opõe a $d\mathbf{r}$ e nulo quando $\mathbf{F} \perp d\mathbf{r}$.

## Trabalho de forças constantes e inclinadas

Quando $\mathbf{F}$ é constante ao longo de um deslocamento retilíneo $\Delta\mathbf{r}$, a integral se simplifica para o produto escalar $W = \mathbf{F}\cdot\Delta\mathbf{r} = F\Delta r\cos\theta$, em que $\theta$ é o ângulo entre $\mathbf{F}$ e $\Delta\mathbf{r}$. Forças normais sobre superfícies estacionárias e forças centrípetas ideais são sempre perpendiculares a $d\mathbf{r}$ e, portanto, realizam trabalho mecânico nulo.

## Trabalho realizado por forças variáveis e molas

Quando a força varia com a posição ao longo de uma dimensão, $W = \int_{x_1}^{x_2} F_x(x)\,dx$ é igual à área com sinal sob a curva força-deslocamento. Para uma mola ideal que obedece à lei de Hooke ($F_s = -kx$ com rigidez $k > 0$ em $\text{N/m}$), o trabalho realizado pela mola de $x_1$ até $x_2$ é $W_s = -\frac{1}{2}k(x_2^2 - x_1^2)$.

## Teorema do trabalho e da energia para a variação da velocidade resultante

Somando o trabalho de cada força que atua sobre a partícula, obtém-se o trabalho resultante $W_{\text{net}} = \sum_i W_i$, que determina diretamente a variação da energia cinética:
$$W_{\text{net}} = \Delta K = \frac{1}{2}m v_2^2 - \frac{1}{2}m v_1^2.$$

## Dedução

Em um referencial inercial, tome o produto escalar de $\mathbf{F}_{\text{net}} = m\,d\mathbf{v}/dt$ com $d\mathbf{r} = \mathbf{v}\,dt$:
$$\mathbf{F}_{\text{net}}\cdot d\mathbf{r} = m\frac{d\mathbf{v}}{dt}\cdot\mathbf{v}\,dt = \frac{1}{2}m\frac{d}{dt}(\mathbf{v}\cdot\mathbf{v})\,dt = d\!\left(\frac{1}{2}m v^2\right).$$
Integrando do estado 1 ao estado 2, obtém-se $W_{\text{net}} = \frac{1}{2}m v_2^2 - \frac{1}{2}m v_1^2 = \Delta K$.

## Exemplo resolvido

Um trenó de carga de massa $m = 8\text{ kg}$ parte com $v_1 = 2\text{ m/s}$ ao longo de um piso horizontal ($+x$ para frente) e desliza $\Delta x = 10\text{ m}$ sob a ação de uma força de reboque horizontal $F = 50\text{ N}$, enquanto o atrito cinético exerce $f_k = 26\text{ N}$ no sentido contrário. Determine o trabalho resultante e a velocidade final $v_2$.

A força de reboque realiza $W_F = (50\text{ N})(10\text{ m}) = 500\text{ J}$ e o atrito realiza $W_f = (-26\text{ N})(10\text{ m}) = -260\text{ J}$, logo $W_{\text{net}} = 500 - 260 = 240\text{ J}$. A energia cinética inicial é $K_1 = \frac{1}{2}(8)(2)^2 = 16\text{ J}$. Assim, $K_2 = K_1 + W_{\text{net}} = 16 + 240 = 256\text{ J}$, o que dá $v_2 = \sqrt{2(256)/8} = \sqrt{64} = 8\text{ m/s}$. Verificação dimensional: $\sqrt{\text{J}/\text{kg}} = \sqrt{\text{m}^2/\text{s}^2} = \text{m/s}$.

## Casos limites e validade

Se $W_{\text{net}} = 0$, a velocidade permanece inalterada ($v_2 = v_1$), mesmo ao longo de trajetórias curvas em que a direção muda continuamente. Se $F_{\text{net}} = 0$ em todos os pontos, $\Delta K = 0$. O teorema do trabalho e da energia para partículas pontuais não leva em conta deformação interna nem aquecimento térmico de corpos deformáveis e, em velocidades relativísticas, $K$ deve ser substituído por $(\gamma - 1)mc^2$.

### Erro comum

Os estudantes costumam calcular o trabalho usando apenas a força de tração aplicada e igualar $W_F = \Delta K$, esquecendo o trabalho negativo realizado pelo atrito ou pela gravidade. O teorema sempre iguala $\Delta K$ ao trabalho resultante de todas as forças que atuam sobre o corpo.

## Conceitos relacionados

Esta aula se apoia na segunda lei de Newton e equação do movimento e em Integrais de linha. Ela prepara o terreno para Potência mecânica e taxa de transferência de energia, Forças conservativas e energia potencial e Coordenadas generalizadas e trabalho virtual.
