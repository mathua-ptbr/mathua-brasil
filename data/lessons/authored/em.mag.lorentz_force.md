# Força magnética de Lorentz e movimento ciclotrônico

Diferentemente de um campo elétrico que acelera cargas estacionárias, um campo magnético exerce força apenas sobre cargas em movimento — e sempre perpendicular tanto à velocidade da partícula quanto ao vetor do campo magnético. Como essa força de produto vetorial é, em todo ponto, perpendicular ao deslocamento, um campo magnético estático realiza trabalho mecânico estritamente nulo e não pode alterar a velocidade nem a energia cinética de uma partícula. Em vez disso, ele desvia as trajetórias em órbitas circulares ou helicoidais cujo raio e frequência orbital governam aceleradores de partículas, espectrômetros de massa e o movimento de elétrons aurorais na magnetosfera terrestre. A combinação de campos elétrico e magnético produz a lei completa da força de Lorentz.

## Módulo da força magnética e regra da mão direita

Uma partícula com carga $q$ movendo-se com velocidade $\mathbf{v}$ através de um campo magnético $\mathbf{B}$ sofre a força magnética
$$\mathbf{F}_B = q(\mathbf{v} \times \mathbf{B}), \qquad F_B = |q| v B \sin\theta,$$
em que $\theta$ é o ângulo entre $\mathbf{v}$ e $\mathbf{B}$. Aponte os dedos da mão direita ao longo de $\mathbf{v}$ e curve-os em direção a $\mathbf{B}$: o polegar indica a direção de $\mathbf{v} \times \mathbf{B}$, que é a direção da força para $q > 0$ e oposta à direção da força para $q < 0$.

## Raio de ciclotron e frequência angular

Quando uma partícula não relativística de massa $m$ e carga $q$ entra perpendicularmente em um campo magnético uniforme $\mathbf{B}$ ($\mathbf{v} \perp \mathbf{B}$), a força magnética fornece a força centrípeta para o movimento circular uniforme:
$$|q| v B = \frac{m v^2}{r} \implies r = \frac{m v}{|q| B}, \qquad \omega_c = \frac{v}{r} = \frac{|q| B}{m}.$$
Notavelmente, a frequência angular de ciclotron $\omega_c$ e o período orbital $T = 2\pi m / (|q| B)$ são independentes da velocidade $v$ da partícula e do raio $r$ da órbita no regime não relativístico.

## Seletor de velocidades com campos elétrico e magnético cruzados

Quando campos uniformes perpendiculares elétrico ($\mathbf{E}$) e magnético ($\mathbf{B}$) atuam simultaneamente sobre um feixe que se move perpendicularmente a ambos, a força de Lorentz total $\mathbf{F} = q(\mathbf{E} + \mathbf{v} \times \mathbf{B})$ se anula quando $q E = q v B$, selecionando uma única velocidade sem desvio
$$v = \frac{E}{B},$$
completamente independente da carga $q$ e da massa $m$ da partícula.

## Definição

A força de Lorentz eletromagnética total sobre uma carga puntual $q$ que se move com velocidade $\mathbf{v}$ em $(\mathbf{r}, t)$ é
$$\mathbf{F} = q\bigl(\mathbf{E}(\mathbf{r}, t) + \mathbf{v} \times \mathbf{B}(\mathbf{r}, t)\bigr).$$
O campo magnético $\mathbf{B}$ (densidade de fluxo magnético) tem unidade SI tesla ($\text{T} = \text{N}/(\text{A}\cdot\text{m}) = \text{kg}/(\text{A}\cdot\text{s}^2)$, dimensão $\text{M}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$). A velocidade $\mathbf{v}$ tem unidade $\text{m/s}$, a carga $q$ tem unidade $\text{C}$ e a frequência de ciclotron $\omega_c$ tem unidade $\text{rad/s}$. A orientação segue um sistema de coordenadas cartesianas destrógiro $(\hat{\mathbf{x}}, \hat{\mathbf{y}}, \hat{\mathbf{z}})$ com $\hat{\mathbf{x}}\times\hat{\mathbf{y}} = \hat{\mathbf{z}}$.

## Dedução

Tome $\mathbf{B} = B\hat{\mathbf{z}}$ uniforme e constante, com velocidade inicial $\mathbf{v}(0) = v_\perp \hat{\mathbf{x}} + v_\parallel \hat{\mathbf{z}}$. A taxa de variação da energia cinética é
$$\frac{dK}{dt} = \mathbf{F}_B \cdot \mathbf{v} = q(\mathbf{v}\times\mathbf{B})\cdot\mathbf{v} = 0,$$
confirmando que a velocidade $v$ é estritamente conservada. A segunda lei de Newton $m\dot{\mathbf{v}} = q(\mathbf{v}\times\mathbf{B})$ separa-se em $m\dot{v}_z = 0$ (deriva constante $v_\parallel$ ao longo de $\hat{\mathbf{z}}$) e equações planas acopladas $\dot{v}_x = \Omega v_y$, $\dot{v}_y = -\Omega v_x$, em que $\Omega = qB/m$. Derivando, obtém-se $\ddot{v}_x + \Omega^2 v_x = 0$, que descreve movimento circular no plano $xy$ com frequência angular $\omega_c = |q|B/m$ e raio $r = v_\perp/\omega_c = m v_\perp / (|q|B)$, combinado com translação uniforme ao longo de $\mathbf{B}$ em uma hélice de passo $2\pi v_\parallel/\omega_c$.

## Exemplo resolvido

Um íon de carbono-12 uma vez ionizado ($m = 2.0 \times 10^{-26}\text{ kg}$, $q = +1.6 \times 10^{-19}\text{ C}$) atravessa em linha reta um seletor de velocidades com $E = 2.4 \times 10^4\text{ V/m}$ e $B_1 = 0.080\text{ T}$, e em seguida entra em uma câmara de campo magnético uniforme $B_2 = 0.50\text{ T}$ perpendicular à sua velocidade. Determine a velocidade selecionada $v$ e o raio $r$ da órbita circular na câmara.

1. Velocidade selecionada:
$$v = \frac{E}{B_1} = \frac{2.4 \times 10^4\text{ V/m}}{0.080\text{ T}} = 3.0 \times 10^5\text{ m/s}.$$
2. Raio de ciclotron em $B_2$:
$$r = \frac{m v}{q B_2} = \frac{(2.0 \times 10^{-26}\text{ kg})(3.0 \times 10^5\text{ m/s})}{(1.6 \times 10^{-19}\text{ C})(0.50\text{ T})} = \frac{6.0 \times 10^{-21}}{8.0 \times 10^{-20}} = 0.075\text{ m} = 7.5\text{ cm}.$$
Verificação de unidades: $(\text{V/m})/\text{T} = (\text{N/C})/(\text{N}\cdot\text{s}/(\text{C}\cdot\text{m})) = \text{m/s}$, e $(\text{kg}\cdot\text{m/s})/(\text{C}\cdot\text{kg}/(\text{C}\cdot\text{s})) = \text{m}$.

## Casos limites e validade

- **Movimento paralelo ($\theta = 0^\circ$ ou $180^\circ$):** $\mathbf{v}\times\mathbf{B} = \mathbf{0}$, de modo que a partícula segue em linha reta sem ser afetada por $\mathbf{B}$.
- **Limite relativístico ($v \to c$):** o momento relativístico $\mathbf{p} = \gamma m\mathbf{v}$ substitui $m\mathbf{v}$, resultando em $r = \gamma m v / (|q|B)$ e reduzindo a frequência orbital para $\omega_c = |q|B/(\gamma m)$, o que exige que os síncrotrons aumentem $B$ ou modulem a frequência de RF à medida que as partículas aceleram.

### Erro comum

Supor que um campo magnético estático acelera uma partícula carregada porque o módulo da força $|q|vB$ é grande, ou esquecer de inverter a direção do polegar na regra da mão direita quando a carga em movimento é negativa (como a de um elétron).

## Conceitos relacionados

Esta aula baseia-se em Campo elétrico e linhas de campo e em Movimento circular uniforme e não uniforme. Ela fornece a base para Força magnética e torque sobre espiras de corrente, Lei de Biot-Savart para correntes estacionárias e Lei de Lenz e força eletromotriz de movimento.
