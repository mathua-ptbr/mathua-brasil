# Momento eletromagnético e tensor de tensões de Maxwell

Os campos eletromagnéticos carregam não apenas energia, mas também momento linear e momento angular. Sempre que a luz incide sobre uma superfície, ela transfere momento e exerce uma pressão de radiação mensurável — empurrando as caudas dos cometas para longe do Sol, levitando microesferas em pinças ópticas e impulsionando velas solares. Mesmo em sistemas estáticos, a terceira lei de Newton pode parecer temporariamente violada entre duas cargas em movimento, a menos que o momento armazenado diretamente dentro do campo eletromagnético seja incluído no balanço total de momento. O tensor de tensões de Maxwell $\mathbf{T}$ quantifica o fluxo de momento eletromagnético através de superfícies, expressando a força eletromagnética total sobre um corpo puramente como uma integral de superfície ao seu redor.

## Densidade de momento eletromagnético e fluxo de radiação

No vácuo, a densidade de momento linear eletromagnético $\mathbf{g}$ (momento por unidade de volume) é estritamente proporcional ao vetor de Poynting $\mathbf{S}$:
$$\mathbf{g} = \frac{\mathbf{S}}{c^2} = \varepsilon_0 (\mathbf{E} \times \mathbf{B}).$$
Como $c^2 = 1/(\mu_0\varepsilon_0) \approx 9 \times 10^{16}\text{ m}^2/\text{s}^2$ é enorme, os campos macroscópicos carregam um momento linear muito modesto em comparação com sua energia; ainda assim, em intensidades ópticas e de laser, esse momento produz acelerações dramáticas em alvos de baixa massa.

## Pressão de radiação em superfícies absorvedoras e refletoras

Uma onda eletromagnética plana de intensidade média $I = \langle S \rangle$ incidindo sobre uma superfície plana em incidência normal entrega um fluxo de momento $I/c$:
- **Absorvedor perfeito:** todo o momento incidente é transferido à superfície, exercendo pressão de radiação
$$P_{\text{abs}} = \frac{I}{c}, \qquad F_{\text{abs}} = \frac{I A}{c} = \frac{P_{\text{feixe}}}{c}.$$
- **Espelho perfeito (refletor):** inverter o momento do fóton dobra o impulso, exercendo o dobro da pressão de radiação
$$P_{\text{ref}} = \frac{2I}{c}, \qquad F_{\text{ref}} = \frac{2 I A}{c} = \frac{2 P_{\text{feixe}}}{c}.$$

## Pressão normal do tensor de tensões eletromagnético sobre uma superfície

As componentes do tensor de tensões de Maxwell são
$$T_{ij} = \varepsilon_0\left(E_i E_j - \frac{1}{2}\delta_{ij} E^2\right) + \frac{1}{\mu_0}\left(B_i B_j - \frac{1}{2}\delta_{ij} B^2\right).$$
Ao longo da direção do campo ($\mathbf{E} = E\hat{\mathbf{z}}$), $T_{zz} = +\frac{1}{2}\varepsilon_0 E^2$ descreve uma tensão para fora (puxando a superfície de um condutor carregado para fora com pressão eletrostática $\frac{1}{2}\varepsilon_0 E^2 = \sigma^2/(2\varepsilon_0)$). Perpendicularmente a um campo magnético ($\mathbf{B} = B\hat{\mathbf{x}}$), $-T_{zz} = +\frac{1}{2\mu_0} B^2$ descreve uma **pressão magnética** para fora, empurrando as paredes de um solenoide ou confinando plasma de fusão.

## Definição

A densidade de momento eletromagnético $\mathbf{g} = \varepsilon_0(\mathbf{E}\times\mathbf{B})$ tem unidade SI $\text{kg}/(\text{m}^2\cdot\text{s}) = \text{N}\cdot\text{s/m}^3$ (dimensão $\text{M}\cdot\text{L}^{-2}\cdot\text{T}^{-1}$). O tensor de tensões de Maxwell $T_{ij}$ tem unidade SI pascal ($\text{Pa} = \text{N/m}^2 = \text{J/m}^3$, dimensão $\text{M}\cdot\text{L}^{-1}\cdot\text{T}^{-2}$). Convenção de sinal: $T_{ij}$ é igual à $i$-ésima componente da força por unidade de área atuando sobre uma superfície com normal externa ao longo de $+\hat{\mathbf{x}}_j$, de modo que a conservação de momento se escreve $\frac{d}{dt}(\mathbf{p}_{\text{mec}} + \mathbf{p}_{\text{campo}}) = \oint_{\partial\mathcal{V}} \mathbf{T}\cdot d\mathbf{A}$.

## Dedução

Escreva a densidade de força de Lorentz $\mathbf{f} = \rho\mathbf{E} + \mathbf{J}\times\mathbf{B}$ e elimine $\rho$ e $\mathbf{J}$ por meio da lei de Gauss e da lei de Ampère-Maxwell:
$$\mathbf{f} = \varepsilon_0(\nabla\cdot\mathbf{E})\mathbf{E} + \left(\frac{1}{\mu_0}\nabla\times\mathbf{B} - \varepsilon_0\frac{\partial\mathbf{E}}{\partial t}\right)\times\mathbf{B}.$$
Reescreva $-\varepsilon_0(\partial\mathbf{E}/\partial t)\times\mathbf{B} = -\varepsilon_0\frac{\partial}{\partial t}(\mathbf{E}\times\mathbf{B}) + \varepsilon_0\mathbf{E}\times(\partial\mathbf{B}/\partial t)$ e aplique a lei de Faraday $\partial\mathbf{B}/\partial t = -\nabla\times\mathbf{E}$ juntamente com $\nabla\cdot\mathbf{B} = 0$:
$$\mathbf{f} + \frac{\partial}{\partial t}\bigl(\varepsilon_0\mathbf{E}\times\mathbf{B}\bigr) = \varepsilon_0\bigl[(\nabla\cdot\mathbf{E})\mathbf{E} - \mathbf{E}\times(\nabla\times\mathbf{E})\bigr] + \frac{1}{\mu_0}\bigl[(\nabla\cdot\mathbf{B})\mathbf{B} - \mathbf{B}\times(\nabla\times\mathbf{B})\bigr] = \nabla\cdot\mathbf{T}.$$
Integrando sobre o volume $\mathcal{V}$, obtém-se $\frac{d\mathbf{p}_{\text{mec}}}{dt} + \frac{d\mathbf{p}_{\text{campo}}}{dt} = \oint_{\partial\mathcal{V}} \mathbf{T}\cdot d\mathbf{A}$, provando a conservação do momento total.

## Exemplo resolvido

A luz solar na órbita da Terra tem intensidade média $I = 1350\text{ W/m}^2$. Encontre a pressão de radiação $P_{\text{ref}}$ e a força total $F_{\text{ref}}$ exercida sobre uma vela solar plana perfeitamente refletora de área $A = 400\text{ m}^2$ voltada para o Sol em incidência normal ($c = 3.0 \times 10^8\text{ m/s}$), além da densidade de momento média no tempo $\langle g \rangle$ do feixe incidente.

1. Densidade de momento incidente:
$$\langle g \rangle = \frac{I}{c^2} = \frac{1350\text{ W/m}^2}{(3.0 \times 10^8\text{ m/s})^2} = 1.50 \times 10^{-14}\text{ kg/(m}^2\cdot\text{s)}.$$
2. Pressão de radiação refletora:
$$P_{\text{ref}} = \frac{2 I}{c} = \frac{2(1350\text{ W/m}^2)}{3.0 \times 10^8\text{ m/s}} = 9.0 \times 10^{-6}\text{ Pa} = 9.0\,\mu\text{Pa}.$$
3. Força de impulso total: $F_{\text{ref}} = P_{\text{ref}} A = (9.0 \times 10^{-6}\text{ N/m}^2)(400\text{ m}^2) = 3.6 \times 10^{-3}\text{ N} = 3.6\text{ mN}$.
Verificação de unidades: $(\text{W/m}^2)/(\text{m/s}) = (\text{N}\cdot\text{m/s})/(\text{m}^3/\text{s}) = \text{N/m}^2 = \text{Pa}$.

## Casos limites e validade

- **Incidência oblíqua ($\theta$ em relação à normal à superfície):** A transferência de momento normal escala como $\cos^2\theta$ para um refletor perfeito ($P_{\text{ref}}(\theta) = (2I/c)\cos^2\theta$), porque tanto a área projetada do feixe quanto a componente normal do momento carregam um fator de $\cos\theta$.
- **Refletância parcial ($0 < R < 1$):** Para uma superfície que reflete a fração $R$ e absorve a fração $1 - R$ em incidência normal, a pressão de radiação interpola suavemente como $P = (1 + R)I/c$.

### Erro comum

Omitir o fator de 2 para um espelho perfeitamente refletor em comparação com um absorvedor negro, ou calcular a pressão eletrostática na superfície de um condutor como $\varepsilon_0 E^2$ em vez de $\frac{1}{2}\varepsilon_0 E^2$ (esquecendo que o campo tem valor médio $\frac{1}{2}E_{\text{out}}$ ao longo da fina camada de carga superficial).

## Conceitos relacionados

Esta aula baseia-se no vetor de Poynting e no balanço de energia eletromagnética e em Momento linear e impulso. Ela conecta a eletrodinâmica clássica diretamente às forças ópticas, ao confinamento de plasma e à conservação relativística do tensor de energia-momento.
