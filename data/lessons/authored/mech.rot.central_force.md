# Redução de força central e potencial efetivo

Duas estrelas orbitando uma à outra no espaço tridimensional começam com seis coordenadas acopladas, mas a redução de força central colapsa todo o problema em uma única equação radial unidimensional! Primeiro, a transformação para coordenadas de centro de massa e relativas converte o problema de dois corpos em uma partícula efetiva de massa reduzida $\mu$ orbitando um centro fixo. Em seguida, a conservação do momento angular confina o movimento a um plano e incorpora a energia cinética azimutal a uma barreira centrífuga repulsiva $L^2/(2\mu r^2)$, criando um potencial unidimensional efetivo $U_{\text{eff}}(r)$ que revela raios circulares, ápsides e estabilidade orbital de imediato.

## Definição

Dois corpos de massas $m_1, m_2 > 0$ ($\text{kg}$) interagindo por meio de um potencial central $U(r)$ ($\text{J}$) que depende apenas da separação $r = \|\mathbf{r}_1 - \mathbf{r}_2\|$ ($\text{m}$) reduzem-se a uma partícula de massa reduzida $\mu = \frac{m_1 m_2}{m_1 + m_2}$ ($\text{kg}$) movendo-se em um plano fixo com coordenadas polares $(r, \theta)$. O momento angular conservado é $L = \mu r^2 \dot{\theta}$ ($\text{kg}\cdot\text{m}^2/\text{s}$). A energia relativa total ($\text{J}$) é
$$E = \frac{1}{2}\mu\dot{r}^2 + U_{\text{eff}}(r), \qquad U_{\text{eff}}(r) = U(r) + \frac{L^2}{2\mu r^2}.$$

## Massa reduzida de dois corpos e confinamento planar

Como a força mútua $\mathbf{F}_{12} = -U'(r)\hat{\mathbf{r}}$ está ao longo de $\mathbf{r} = \mathbf{r}_1 - \mathbf{r}_2$, o torque relativo se anula ($\mathbf{r} \times \mathbf{F}_{12} = \mathbf{0}$), conservando $\mathbf{L} = \mu\mathbf{r}\times\dot{\mathbf{r}}$. Como $\mathbf{r}\cdot\mathbf{L} = 0$ em todos os instantes, a trajetória relativa permanece permanentemente no plano perpendicular a $\mathbf{L}$.

## Potencial efetivo e raios de órbitas circulares

Os equilíbrios da equação radial unidimensional $\mu\ddot{r} = -U_{\text{eff}}'(r)$ correspondem a órbitas circulares de raio constante $r_0$ onde
$$U_{\text{eff}}'(r_0) = U'(r_0) - \frac{L^2}{\mu r_0^3} = 0 \iff F(r_0) = -\frac{L^2}{\mu r_0^3} = -\frac{\mu v^2}{r_0}.$$
Para a gravidade $U(r) = -k/r$ ($k = G m_1 m_2$), isso fixa $r_0 = L^2/(\mu k)$ e $U_{\text{eff}}(r_0) = -\mu k^2/(2L^2)$. Os pontos de retorno $r_{\min}$ (periapsis) e $r_{\max}$ (apoapsis) satisfazem $U_{\text{eff}}(r) = E$.

## Estabilidade radial de órbitas circulares e o teste de Bertrand

Uma órbita circular em $r_0$ é radialmente estável se e somente se $U_{\text{eff}}''(r_0) > 0$. Para uma força atrativa de lei de potência $F(r) = -C r^n$, verificar $U_{\text{eff}}''(r_0) > 0$ prova que as órbitas circulares são estáveis se e somente se $n > -3$ (assim, o inverso do quadrado $n = -2$ e a força de Hooke $n = +1$ são estáveis, enquanto o inverso do cubo $n = -3$ é marginal e o inverso da quarta potência $n = -4$ é instável). Pequenas perturbações radiais em torno de uma órbita circular estável oscilam com frequência epicíclica $\omega_r = \sqrt{U_{\text{eff}}''(r_0)/\mu}$.

## Dedução

Escreva a energia cinética relativa em coordenadas polares: $K = \frac{1}{2}\mu(\dot{r}^2 + r^2\dot{\theta}^2)$. Elimine $\dot{\theta} = L/(\mu r^2)$ usando o momento angular constante $L$:
$$K = \frac{1}{2}\mu\dot{r}^2 + \frac{1}{2}\mu r^2\left(\frac{L}{\mu r^2}\right)^2 = \frac{1}{2}\mu\dot{r}^2 + \frac{L^2}{2\mu r^2}.$$
Somando $U(r)$ obtém-se $E = \frac{1}{2}\mu\dot{r}^2 + U_{\text{eff}}(r)$. Derivando em relação ao tempo obtém-se $\mu\ddot{r} = -U_{\text{eff}}'(r) = F(r) + L^2/(\mu r^3)$. Derivando novamente em $r_0$, onde $L^2/(\mu r_0^3) = -F(r_0)$, obtém-se
$$U_{\text{eff}}''(r_0) = -F'(r_0) + \frac{3L^2}{\mu r_0^4} = -F'(r_0) - \frac{3F(r_0)}{r_0}.$$
Para $F(r) = -C r^n$ ($C > 0$), $U_{\text{eff}}''(r_0) = C(n + 3)r_0^{n-1} > 0 \iff n > -3$.

## Exemplo resolvido

Uma partícula de massa $\mu = 2\text{ kg}$ move-se em um potencial atrativo de inverso do quadrado $U(r) = -16/r$ (joules, $r$ em metros, logo $k = 16\text{ J}\cdot\text{m}$) com momento angular $L = 8\text{ kg}\cdot\text{m}^2/\text{s}$. Encontre o raio da órbita circular $r_0$, o potencial efetivo mínimo $U_{\text{eff}}(r_0)$ e a frequência de oscilação radial $\omega_r$ em torno de $r_0$.

Escreva $U_{\text{eff}}(r) = -16/r + 64/(4r^2) = -16/r + 16/r^2$. Faça $U_{\text{eff}}'(r) = 16/r^2 - 32/r^3 = 0 \implies r_0 = 2\text{ m}$. Em $r_0 = 2\text{ m}$, $U_{\text{eff}}(2) = -16/2 + 16/4 = -8 + 4 = -4\text{ J}$. Calcule a segunda derivada: $U_{\text{eff}}''(r) = -32/r^3 + 96/r^4$, logo $U_{\text{eff}}''(2) = -32/8 + 96/16 = -4 + 6 = 2\text{ N/m} > 0$ (estável). Assim,
$$\omega_r = \sqrt{\frac{U_{\text{eff}}''(2)}{\mu}} = \sqrt{\frac{2\text{ N/m}}{2\text{ kg}}} = 1\text{ rad/s},$$
que é igual à velocidade angular orbital $\dot{\theta} = L/(\mu r_0^2) = 8/(2\cdot 4) = 1\text{ rad/s}$ (o que explica por que as órbitas de Kepler se fecham perfeitamente!).

## Casos limites e validade

Quando $m_2 \to \infty$, $\mu = m_1 m_2/(m_1 + m_2) \to m_1$, recuperando o limite de um corpo com centro fixo. Quando $L = 0$, a barreira centrífuga se anula e a partícula mergulha diretamente na origem. Quando $L > 0$, a barreira $L^2/(2\mu r^2)$ impede que a partícula alcance $r = 0$ em qualquer potencial menos singular que $-1/r^2$. A redução de força central pressupõe forças de par estritamente isoladas; um terceiro corpo gravitante quebra a integrabilidade exata.

### Erro comum

Os estudantes frequentemente confundem o termo do potencial centrífugo $+L^2/(2\mu r^2)$ com um sinal negativo ou confundem a massa reduzida $\mu$ com a massa média $(m_1 + m_2)/2$. Observe que $\mu$ é sempre estritamente menor que a mais leve das duas massas ($\mu < \min(m_1, m_2)$) e é igual a $m/2$ para duas massas iguais.

## Conceitos relacionados

Esta aula baseia-se em Gravitação newtoniana e lei de Gauss para a gravidade e Torque e momento angular de uma partícula. Ela leva diretamente às Leis de Kepler e mecânica orbital e à Equação de Schrödinger radial em potenciais centrais.
