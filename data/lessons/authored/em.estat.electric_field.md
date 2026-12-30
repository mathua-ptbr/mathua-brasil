# Campo elétrico e linhas de campo

Em vez de tratar a interação eletrostática como ação instantânea à distância, o eletromagnetismo descreve toda distribuição de cargas como criadora de um campo elétrico vetorial em todo o espaço ao redor. Uma carga de prova colocada em qualquer ponto responde localmente ao valor do campo naquele ponto. As linhas de campo fornecem um mapa geométrico desse campo vetorial: sua tangente dá a direção da força sobre uma carga positiva; sua densidade local indica o módulo do campo. Na eletrostática, as linhas de campo originam-se em cargas positivas, terminam em cargas negativas ou se estendem ao infinito sem nunca se cruzarem ou formarem laços fechados.

## Intensidade do campo elétrico de uma carga puntiforme

Uma única carga fonte $q$ localizada na posição $\mathbf{r}'$ estabelece um campo elétrico no ponto de observação $\mathbf{r}$ dado por
$$\mathbf{E}(\mathbf{r}) = \frac{1}{4\pi\varepsilon_0}\frac{q}{|\mathbf{r} - \mathbf{r}'|^2}\hat{\mathbf{R}}, \qquad \hat{\mathbf{R}} = \frac{\mathbf{r} - \mathbf{r}'}{|\mathbf{r} - \mathbf{r}'|}.$$
Para $q > 0$ o campo aponta radialmente para fora; para $q < 0$ aponta radialmente para dentro. A superposição permite calcular o campo de $N$ cargas puntiformes como $\mathbf{E}(\mathbf{r}) = \sum_{i=1}^N \mathbf{E}_i(\mathbf{r})$.

## Força e aceleração de uma carga de prova em um campo uniforme

Uma vez conhecido $\mathbf{E}(\mathbf{r})$, a força eletrostática sobre uma partícula de carga $q_0$ e massa $m$ colocada em $\mathbf{r}$ é $\mathbf{F} = q_0 \mathbf{E}(\mathbf{r})$. Dentro de um campo uniforme $\mathbf{E} = E_0 \hat{\mathbf{x}}$ em que forças não elétricas são desprezíveis, a segunda lei de Newton fornece aceleração constante
$$a_x = \frac{q_0 E_0}{m}.$$
Uma carga positiva acelera ao longo de $\mathbf{E}$, enquanto uma carga negativa, como um elétron, acelera em sentido oposto a $\mathbf{E}$.

## Campo elétrico de um anel carregado finito no eixo

Distribuições contínuas de carga substituem somas discretas por integrais sobre densidade linear $\lambda$, densidade superficial $\sigma$ ou densidade volumétrica $\rho$. Para um anel fino de raio $R$ carregando carga total uniforme $Q$ no plano $xy$ centrado na origem, a simetria cancela todas as componentes radiais do campo em um ponto $(0, 0, z)$ sobre o eixo $z$, restando apenas
$$E_z(z) = \frac{1}{4\pi\varepsilon_0}\frac{Q z}{(z^2 + R^2)^{3/2}}.$$

## Definição

O campo elétrico no ponto $\mathbf{r}$ é definido operacionalmente como a força limite por unidade de carga de prova:
$$\mathbf{E}(\mathbf{r}) = \lim_{q_0 \to 0} \frac{\mathbf{F}(\mathbf{r})}{q_0}.$$
Sua unidade no SI é newton por coulomb ($\text{N/C}$), identicamente igual a volt por metro ($\text{V/m}$), com dimensões $\text{M}\cdot\text{L}\cdot\text{T}^{-3}\cdot\text{I}^{-1}$. O limite $q_0 \to 0$ garante que a carga de prova não redistribua as cargas fonte que produzem o campo. Em coordenadas cartesianas $(x, y, z)$, as componentes do campo satisfazem $F_i = q_0 E_i$ para cada eixo $i \in \{x, y, z\}$.

## Dedução

Divida um anel uniformemente carregado de raio $R$ e densidade linear de carga $\lambda = Q/(2\pi R)$ em arcos infinitesimais de comprimento $ds = R\,d\phi$ carregando carga $dq = \lambda\,ds$. Cada elemento está à distância $r = \sqrt{z^2 + R^2}$ do ponto axial $(0, 0, z)$ e contribui com módulo de campo $dE = k_e\,dq/(z^2 + R^2)$. Como cada elemento de arco no ângulo $\phi$ forma par com um elemento oposto em $\phi + \pi$, as componentes horizontais perpendiculares ao eixo se cancelam identicamente. A componente axial é $dE_z = dE\cos\alpha$, em que $\cos\alpha = z/\sqrt{z^2 + R^2}$. Integrando $\phi$ de 0 a $2\pi$ multiplica-se por $2\pi R$ e obtém-se
$$E_z(z) = \int_0^{2\pi} k_e \frac{\lambda R\,d\phi}{z^2 + R^2}\frac{z}{\sqrt{z^2 + R^2}} = \frac{k_e Q z}{(z^2 + R^2)^{3/2}}.$$

## Exemplo resolvido

Um anel circular fino de raio $R = 0,40\text{ m}$ carrega carga uniforme $Q = 5,0\,\mu\text{C}$. Encontre o campo elétrico axial em $z = 0,30\text{ m}$ usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$.

1. Calcule a distância oblíqua: $\sqrt{z^2 + R^2} = \sqrt{0,30^2 + 0,40^2} = 0,50\text{ m}$, logo $(z^2 + R^2)^{3/2} = (0,50)^3 = 0,125\text{ m}^3$.
2. Substitua na fórmula do anel axial:
$$E_z = (9 \times 10^9)\frac{(5,0 \times 10^{-6})(0,30)}{0,125} = \frac{1,35 \times 10^4}{0,125} = 1,08 \times 10^5\text{ N/C} = 108\text{ kN/C}.$$
Verificação de unidades: $(\text{N}\cdot\text{m}^2/\text{C}^2)\cdot(\text{C}\cdot\text{m})/\text{m}^3 = \text{N/C}$. Como $Q > 0$ e $z > 0$, o campo aponta na direção $+z$.

## Casos limites e validade

- **Centro do anel ($z \to 0$):** $E_z \to 0$ suavemente, pois as atrações radiais de todos os lados se equilibram simetricamente.
- **Limite de campo distante ($|z| \gg R$):** $(z^2 + R^2)^{3/2} \approx |z|^3$, logo $E_z \approx k_e Q / z^2\,\operatorname{sgn}(z)$, recuperando uma carga puntiforme de carga total $Q$.
- **Campo axial máximo:** Derivando $E_z(z)$ obtêm-se extremos em $z = \pm R/\sqrt{2}$, mostrando por que a intensidade do campo não decresce monotonicamente a partir do centro.

### Erro comum

Supor que o campo elétrico de um anel carregado é mais intenso em seu centro geométrico $z = 0$, ou esquecer o fator de projeção geométrica $\cos\alpha = z/\sqrt{z^2 + R^2}$ e escrever $k_e Q / (z^2 + R^2)$ em vez de $k_e Q z / (z^2 + R^2)^{3/2}$.

## Conceitos relacionados

Esta aula baseia-se na lei de Coulomb e na superposição de cargas puntiformes e em Integrais triplas sobre uma caixa. Ela fornece a base para a lei de Gauss para o fluxo elétrico, Potencial elétrico e campos eletrostáticos conservativos e Força magnética de Lorentz e movimento ciclotrônico.
