# Tensor relativístico de campo eletromagnético

Os campos elétrico e magnético não são entidades separadas e independentes: o que um observador inercial mede como um campo elétrico puramente estático em torno de uma carga puntiforme, um observador em movimento mede como *tanto* um campo elétrico quanto um campo magnético proveniente da corrente em movimento! A relatividade especial unifica as seis componentes de $\mathbf{E}$ e $\mathbf{B}$ em um único tensor antissimétrico de posto 2, $4 \times 4$, $F^{\mu\nu}$, o **tensor de campo eletromagnético** (tensor de Faraday). Assim como as transformações de Lorentz misturam as coordenadas de espaço e tempo, transformar $F^{\mu\nu}$ entre referenciais inerciais mistura as componentes elétrica e magnética perpendiculares à velocidade do boost, deixando as componentes longitudinais estritamente inalteradas.

## Componentes do tensor antissimétrico de Faraday a partir de E e B

Usando a métrica do espaço-tempo $\eta_{\mu\nu} = \operatorname{diag}(-1, +1, +1, +1)$ e o quadripotencial $A^\mu = (V/c, \mathbf{A})$, o tensor de campo contravariante $F^{\mu\nu} = \partial^\mu A^\nu - \partial^\nu A^\mu$ é antissimétrico ($F^{\mu\nu} = -F^{\nu\mu}$, todas as entradas diagonais nulas):
$$F^{\mu\nu} = \begin{pmatrix} 0 & E_x/c & E_y/c & E_z/c \\ -E_x/c & 0 & B_z & -B_y \\ -E_y/c & -B_z & 0 & B_x \\ -E_z/c & B_y & -B_x & 0 \end{pmatrix}$$
(com a assinatura métrica $+,-,-,-$, os sinais da linha superior/coluna esquerda mudam para $F^{0i} = -E_i/c$; sempre declare explicitamente a convenção de assinatura!). Como uma matriz antissimétrica $4 \times 4$ tem $4(4-1)/2 = 6$ entradas independentes, ela acomoda $(E_x, E_y, E_z, B_x, B_y, B_z)$ sem nenhuma redundância.

## Transformação de Lorentz dos campos elétrico e magnético transversais

Sob um boost de Lorentz ao longo do eixo $+x$ com velocidade $v = \beta c$ e fator de Lorentz $\gamma = 1/\sqrt{1 - \beta^2}$, as componentes de $\mathbf{E}$ e $\mathbf{B}$ perpendiculares à velocidade do boost se misturam linearmente:
$$E_y' = \gamma(E_y - v B_z), \qquad E_z' = \gamma(E_z + v B_y),$$
$$B_y' = \gamma\left(B_y + \frac{v}{c^2} E_z\right), \qquad B_z' = \gamma\left(B_z - \frac{v}{c^2} E_y\right).$$
Observe que mover-se através de um campo magnético puro ($E_y = 0, B_z \neq 0$) gera um campo elétrico real $E_y' = -\gamma v B_z$ no referencial em movimento!

## Campos longitudinais invariantes ao longo do eixo do boost

As componentes do campo paralelas à velocidade relativa do boost $\mathbf{v} = v\hat{\mathbf{x}}$ são completamente inalteradas pela transformação de Lorentz:
$$E_x' = E_x, \qquad B_x' = B_x.$$
De forma mais compacta em notação vetorial, para uma velocidade de boost arbitrária $\mathbf{v}$: $\mathbf{E}'_\parallel = \mathbf{E}_\parallel$, $\mathbf{B}'_\parallel = \mathbf{B}_\parallel$, $\mathbf{E}'_\perp = \gamma(\mathbf{E}_\perp + \mathbf{v}\times\mathbf{B})$ e $\mathbf{B}'_\perp = \gamma(\mathbf{B}_\perp - \frac{1}{c^2}\mathbf{v}\times\mathbf{E})$.

## Definição

No SI, todas as entradas do tensor de Faraday $F^{\mu\nu}$ têm exatamente a mesma unidade: tesla ($\text{T} = \text{V}\cdot\text{s/m}^2$, dimensão $\text{M}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$), pois $E/c$ tem unidades $(\text{V/m})/(\text{m/s}) = \text{T}$. A quadriposição é $x^\mu = (ct, x, y, z)$, a razão de velocidades adimensional é $\beta = v/c \in (-1, 1)$ e o fator de Lorentz é $\gamma = (1 - \beta^2)^{-1/2} \ge 1$. Sob a matriz de Lorentz $\Lambda^\mu{}_\alpha$, o tensor se transforma como $F'^{\mu\nu} = \Lambda^\mu{}_\alpha \Lambda^\nu{}_\beta F^{\alpha\beta}$.

## Dedução

Comece pelo quadripotencial $A^\mu = (V/c, A_x, A_y, A_z)$ e pela métrica $\eta_{\mu\nu} = \operatorname{diag}(-1, +1, +1, +1)$, de modo que $\partial^\mu = (-\frac{1}{c}\partial_t, \partial_x, \partial_y, \partial_z)$. Calcular $F^{0i} = \partial^0 A^i - \partial^i A^0 = -\frac{1}{c}\partial_t A_i - \frac{1}{c}\partial_i V = \frac{1}{c}(-\nabla V - \partial_t\mathbf{A})_i = E_i/c$ juntamente com $F^{12} = \partial_x A_y - \partial_y A_x = B_z$ constrói o tensor completo. Agora aplique um boost padrão ao longo de $+x$ com entradas da matriz $\Lambda^0{}_0 = \Lambda^1{}_1 = \gamma$, $\Lambda^0{}_1 = \Lambda^1{}_0 = -\gamma\beta$ e $\Lambda^2{}_2 = \Lambda^3{}_3 = 1$:
- $F'^{01} = \Lambda^0{}_\alpha \Lambda^1{}_\beta F^{\alpha\beta} = (\gamma^2 - \gamma^2\beta^2) F^{01} = F^{01} \implies E_x' = E_x$.
- $F'^{02} = \Lambda^0{}_0 \Lambda^2{}_2 F^{02} + \Lambda^0{}_1 \Lambda^2{}_2 F^{12} = \gamma(E_y/c) - \gamma\beta B_z \implies E_y' = \gamma(E_y - v B_z)$.
- $F'^{12} = \Lambda^1{}_0 \Lambda^2{}_2 F^{02} + \Lambda^1{}_1 \Lambda^2{}_2 F^{12} = -\gamma\beta(E_y/c) + \gamma B_z \implies B_z' = \gamma(B_z - (v/c^2)E_y)$.

## Exemplo resolvido

No referencial de laboratório $S$, um campo eletromagnético uniforme tem $\mathbf{E} = (30\hat{\mathbf{x}} + 60\hat{\mathbf{y}})\text{ kV/m}$ e $\mathbf{B} = (0.20\hat{\mathbf{x}} + 0.50\hat{\mathbf{z}})\text{ mT}$. O referencial $S'$ se move ao longo de $+x$ com velocidade $v = 0.60 c$ ($\beta = 0.60$, $\gamma = 1/\sqrt{1 - 0.36} = 1.25$, $c = 3.00 \times 10^8\text{ m/s}$). Encontre $E_x'$, $E_y'$ e $B_z'$ no referencial $S'$.

1. A componente longitudinal não muda: $E_x' = E_x = 30\text{ kV/m}$.
2. Calcule $v B_z = (0.60 \times 3.00 \times 10^8\text{ m/s})(0.50 \times 10^{-3}\text{ T}) = 9.0 \times 10^4\text{ V/m} = 90\text{ kV/m}$. Então
$$E_y' = \gamma(E_y - v B_z) = 1.25(60 - 90)\text{ kV/m} = -37.5\text{ kV/m}.$$
3. Calcule $(v/c^2)E_y = (\beta/c)E_y = (0.60 / (3.00 \times 10^8))(6.0 \times 10^4) = 1.20 \times 10^{-4}\text{ T} = 0.12\text{ mT}$. Então
$$B_z' = \gamma\left(B_z - \frac{v}{c^2}E_y\right) = 1.25(0.50 - 0.12)\text{ mT} = 0.475\text{ mT}.$$
Verificação de unidades: $(\text{m/s})\cdot\text{T} = \text{V/m}$, e $(\text{m/s})/(\text{m/s})^2 \cdot (\text{V/m}) = \text{T}$.

## Casos limites e validade

- **Limite galileano de baixa velocidade ($v \ll c$, $\gamma \approx 1$):** $E_y' \approx E_y - v B_z$ reproduz a força eletromotriz de movimento não relativística $\mathbf{E}' \approx \mathbf{E} + \mathbf{v}\times\mathbf{B}$, enquanto a correção magnética $(v/c^2)E_y$ é suprimida por $1/c^2$ (a razão pela qual o magnetismo parece minúsculo até que se atinjam correntes ou altas velocidades).
- **Escopo de referenciais inerciais:** A transformação do espaço-tempo plano $F' = \Lambda F \Lambda^T$ vale globalmente entre referenciais inerciais na relatividade especial; referenciais acelerados ou de espaço-tempo curvo exigem derivadas covariantes na relatividade geral.

### Erro comum

Aplicar o fator de Lorentz $\gamma$ às componentes longitudinais $E_x$ e $B_x$ (componentes paralelas à velocidade do boost nunca mudam!), ou inverter o sinal de $\mathbf{v}\times\mathbf{B}$ entre um boost do referencial $S'$ ao longo de $+\mathbf{v}$ versus uma partícula se movendo a $+\mathbf{v}$.

## Conceitos relacionados

Esta aula se baseia em Potenciais eletrodinâmicos e gauge de Lorenz e em Energia relativística e quadrimomento. Ela fornece a base para Equações de Maxwell covariantes e invariantes de campo e para Fibrados principais, potenciais de gauge e derivadas covariantes.
