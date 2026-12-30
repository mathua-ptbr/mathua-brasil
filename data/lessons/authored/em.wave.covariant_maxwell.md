# Equações de Maxwell covariantes e invariantes de campo

Escrever as equações de Maxwell em termos do tensor de Faraday $F^{\mu\nu}$, de seu dual de Hodge $G^{\mu\nu}$ e da quadricorrente $J^\mu = (c\rho, \mathbf{J})$ reduz todas as oito equações diferenciais escalares a apenas duas equações tensoriais manifestamente covariantes de Lorentz. Essa formulação prova diretamente que o eletromagnetismo de Maxwell assume exatamente a mesma forma matemática em todo referencial inercial, sem necessidade de um éter luminífero. Melhor ainda, contrair $F^{\mu\nu}$ consigo mesmo e com seu dual produz dois **invariantes de Lorentz** — combinações de $\mathbf{E}$ e $\mathbf{B}$ que todo observador inercial mede de forma idêntica — permitindo classificar instantaneamente se um campo pode ser transformado em um campo puramente elétrico ou puramente magnético.

## Primeiro invariante de Lorentz a partir dos campos E e B

Contrair o tensor de Faraday consigo mesmo forma o invariante escalar de Lorentz
$$\frac{1}{2} F_{\mu\nu} F^{\mu\nu} = B^2 - \frac{E^2}{c^2} = \text{invariante}$$
(equivalentemente, $I_1 = E^2/c^2 - B^2$ tem o mesmo valor em todo referencial inercial). Se $E > c B$ em um referencial ($B^2 - E^2/c^2 < 0$), então $E' > c B'$ em *todo* referencial inercial: nenhum boost pode eliminar o campo elétrico. Reciprocamente, se $c B > E$, nenhum boost pode eliminar o campo magnético.

## Segundo invariante de Lorentz pseudoscalar E escalar B

Contrair $F^{\mu\nu}$ com seu tensor dual $G_{\mu\nu} = \frac{1}{2}\epsilon_{\mu\nu\alpha\beta} F^{\alpha\beta}$ produz um segundo invariante de Lorentz (estritamente um pseudoscalar, que troca de sinal sob reflexão de paridade espacial):
$$\frac{1}{4} G_{\mu\nu} F^{\mu\nu} = -\frac{\mathbf{E}\cdot\mathbf{B}}{c} \implies I_2 = \mathbf{E}\cdot\mathbf{B} = \text{invariante}.$$
Se $\mathbf{E}$ e $\mathbf{B}$ são perpendiculares ($\mathbf{E}\cdot\mathbf{B} = 0$) em um referencial inercial, eles permanecem perpendiculares em todo referencial! Para uma onda plana no vácuo, *ambos* os invariantes se anulam identicamente: $E^2/c^2 - B^2 = 0$ e $\mathbf{E}\cdot\mathbf{B} = 0$.

## Continuidade da quadricorrente e transformação da densidade de carga por boost

A densidade de carga $\rho$ e a densidade de corrente $\mathbf{J}$ combinam-se na **quadricorrente** $J^\mu = (c\rho, J_x, J_y, J_z)$, transformando a conservação de carga na equação escalar covariante $\partial_\mu J^\mu = \frac{\partial\rho}{\partial t} + \nabla\cdot\mathbf{J} = 0$. Sob um boost de Lorentz com velocidade $v = \beta c$ ao longo de $+x$:
$$\rho' = \gamma\left(\rho - \frac{v}{c^2} J_x\right), \qquad J_x' = \gamma(J_x - v\rho).$$
Assim, um fio neutro ($\rho = 0, J_x \neq 0$) adquire uma densidade de carga líquida não nula $\rho' = -\gamma v J_x / c^2$ em um referencial em movimento, explicando diretamente as forças magnéticas sobre cargas em movimento como eletrostática relativística!

## Definição

Com a métrica $\eta_{\mu\nu} = \operatorname{diag}(-1, +1, +1, +1)$, as duas **equações de Maxwell covariantes** são
$$\partial_\mu F^{\mu\nu} = \mu_0 J^\nu \quad (\text{inomogênea}), \qquad \partial_\mu G^{\mu\nu} = 0 \quad (\text{homogênea, equivalentemente } \partial_\lambda F_{\mu\nu} + \partial_\mu F_{\nu\lambda} + \partial_\nu F_{\lambda\mu} = 0).$$
Aqui $J^\mu = (c\rho, \mathbf{J})$ tem unidade SI $\text{A/m}^2$ ($\text{I}\cdot\text{L}^{-2}$). O primeiro invariante $B^2 - E^2/c^2$ tem unidade SI $\text{T}^2$; o segundo invariante $\mathbf{E}\cdot\mathbf{B}$ tem unidade SI $\text{V}\cdot\text{T/m}$. Ambos os invariantes são estritamente inalterados sob todos os boosts de Lorentz próprios e rotações espaciais.

## Dedução

Calcule a contração $F_{\mu\nu} F^{\mu\nu}$ diretamente usando $F_{0i} = -F^{0i} = -E_i/c$ e $F_{ij} = +F^{ij} = \epsilon_{ijk} B_k$ (já que baixar um índice temporal troca o sinal, enquanto baixar dois índices espaciais preserva o sinal):
$$F_{\mu\nu} F^{\mu\nu} = 2\sum_{i=1}^3 F_{0i} F^{0i} + \sum_{i,j=1}^3 F_{ij} F^{ij} = -2\frac{E^2}{c^2} + 2 B^2 = 2\left(B^2 - \frac{E^2}{c^2}\right).$$
Como uma contração tensorial completa sem índices livres é um escalar de Lorentz, $B^2 - E^2/c^2$ é estritamente independente do referencial. De modo análogo, tomando $\partial_\nu(\partial_\mu F^{\mu\nu}) = \mu_0 \partial_\nu J^\nu$: como $\partial_\nu \partial_\mu$ é simétrico enquanto $F^{\mu\nu}$ é antissimétrico, o lado esquerdo se anula identicamente, provando a conservação covariante de carga $\partial_\nu J^\nu = 0$ diretamente a partir das equações de Maxwell!

## Exemplo resolvido

No referencial $S$, um campo uniforme tem $\mathbf{E} = (6.0 \times 10^8\text{ V/m})\hat{\mathbf{y}}$ e $\mathbf{B} = (2.5\text{ T})\hat{\mathbf{z}}$ (tome $c = 3.00 \times 10^8\text{ m/s}$). Calcule ambos os invariantes $B^2 - E^2/c^2$ e $\mathbf{E}\cdot\mathbf{B}$, decida se existe um referencial inercial em que $\mathbf{E}' = \mathbf{0}$ e determine o campo magnético $B'$ nesse referencial.

1. Converta $E/c = (6.0 \times 10^8)/(3.00 \times 10^8) = 2.0\text{ T}$.
2. Primeiro invariante: $B^2 - E^2/c^2 = (2.5)^2 - (2.0)^2 = 6.25 - 4.00 = +2.25\text{ T}^2 > 0$.
3. Segundo invariante: $\mathbf{E}\cdot\mathbf{B} = 0$ (já que $\hat{\mathbf{y}} \perp \hat{\mathbf{z}}$).
4. Como $\mathbf{E}\cdot\mathbf{B} = 0$ e $B^2 - E^2/c^2 > 0$, um boost com $v = E/B = (6.0 \times 10^8)/2.5 = 2.4 \times 10^8\text{ m/s} = 0.80 c$ ao longo de $+x$ faz $\mathbf{E}' = \mathbf{0}$! Nesse referencial, a invariância fixa imediatamente
$$(B')^2 - 0 = 2.25\text{ T}^2 \implies B' = \sqrt{2.25} = 1.50\text{ T}.$$
Verificação de unidades: $E/c$ tem unidade $(\text{V/m})/(\text{m/s}) = \text{T}$, então $B^2 - E^2/c^2$ tem unidade $\text{T}^2$ e $B'$ tem unidade $\text{T}$.

## Casos limites e validade

- **Onda eletromagnética nula ($B^2 - E^2/c^2 = 0$ e $\mathbf{E}\cdot\mathbf{B} = 0$):** Nenhum dos campos pode jamais ser eliminado por boost; todo observador vê uma onda com $E' = c B'$ e $\mathbf{E}' \perp \mathbf{B}'$ viajando à velocidade $c$.
- **Campos não ortogonais ($\mathbf{E}\cdot\mathbf{B} \neq 0$):** Nenhum referencial pode tornar $\mathbf{E}' = \mathbf{0}$ ou $\mathbf{B}' = \mathbf{0}$, pois $\mathbf{E}'\cdot\mathbf{B}'$ deve permanecer não nulo; o referencial mais conveniente torna $\mathbf{E}'$ e $\mathbf{B}'$ paralelos ou antiparalelos.

### Erro comum

Comparar $E$ e $B$ numericamente sem dividir $E$ por $c$ (escrever $B^2 - E^2$ mistura unidades SI incompatíveis $\text{T}^2$ e $\text{V}^2/\text{m}^2$), ou supor que qualquer campo com $B > E/c$ pode ser transformado em $\mathbf{E}' = \mathbf{0}$ sem antes verificar $\mathbf{E}\cdot\mathbf{B} = 0$.

## Conceitos relacionados

Esta aula se baseia em Tensor relativístico do campo eletromagnético e em Relatividade especial e transformações de Lorentz. Ela fornece a base para Curvatura de Yang-Mills, ação e equações de campo.
