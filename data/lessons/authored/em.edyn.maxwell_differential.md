# Equações de Maxwell na forma diferencial

As quatro equações de Maxwell na forma diferencial comprimem toda a eletricidade, o magnetismo e a óptica clássicos em quatro relações diferenciais parciais locais satisfeitas em cada ponto $(\mathbf{r}, t)$ do espaço-tempo. Duas equações de divergência fixam localmente as fontes de $\mathbf{E}$ e $\mathbf{B}$, enquanto duas equações de rotacional acoplam a circulação espacial de cada campo à variação temporal do outro. Juntamente com a lei da força de Lorentz $\mathbf{F} = q(\mathbf{E} + \mathbf{v}\times\mathbf{B})$, elas governam todo fenômeno eletromagnético clássico, da polarizabilidade atômica e dos microchips à radiodifusão e à astrofísica relativística, permanecendo exatas até escalas em que a eletrodinâmica quântica assume o controle.

## Densidade de carga local e solenoidabilidade a partir das equações de divergência

As duas equações de divergência do sistema de Maxwell no vácuo são
$$\nabla \cdot \mathbf{E} = \frac{\rho}{\varepsilon_0}, \qquad \nabla \cdot \mathbf{B} = 0.$$
A lei de Gauss associa o espalhamento local para fora de $\mathbf{E}$ diretamente à densidade volumétrica de carga $\rho$. A lei de Gauss para o magnetismo proíbe monopolos magnéticos: qualquer campo magnético fisicamente válido $\mathbf{B}(x, y, z, t)$ deve satisfazer $\partial B_x/\partial x + \partial B_y/\partial y + \partial B_z/\partial z = 0$ identicamente em todos os pontos.

## Rotacional de Faraday ligando a variação espacial de E à variação temporal de B

A lei de Faraday na forma diferencial acopla o rotacional espacial do campo elétrico à derivada temporal negativa do campo magnético:
$$\nabla \times \mathbf{E} = -\frac{\partial \mathbf{B}}{\partial t}.$$
Para uma onda transversal ou um campo em rampa como $\mathbf{E} = E_y(x, t)\hat{\mathbf{y}}$, o rotacional se reduz a $(\partial E_y/\partial x)\hat{\mathbf{z}} = -\partial B_z/\partial t\,\hat{\mathbf{z}}$, amarrando firmemente os gradientes espaciais de $\mathbf{E}$ às variações temporais de $\mathbf{B}$.

## Rotacional de Ampère-Maxwell combinando correntes de condução e de deslocamento

A lei de Ampère-Maxwell acopla o rotacional espacial de $\mathbf{B}$ tanto à densidade de corrente de condução $\mathbf{J}$ quanto à densidade de corrente de deslocamento no vácuo $\varepsilon_0\,\partial\mathbf{E}/\partial t$:
$$\nabla \times \mathbf{B} = \mu_0 \mathbf{J} + \mu_0 \varepsilon_0 \frac{\partial \mathbf{E}}{\partial t}.$$
Observe a constante $\mu_0\varepsilon_0 = 1/c^2$, em que $c \approx 2{,}998 \times 10^8\text{ m/s}$ é a velocidade da luz no vácuo. No espaço sem fontes ($\rho = 0, \mathbf{J} = \mathbf{0}$), as duas equações de rotacional são completamente simétricas a menos do sinal negativo e do fator $1/c^2$.

## Definição

No SI, as equações de Maxwell na forma diferencial no vácuo são:
1. $\nabla\cdot\mathbf{E} = \rho/\varepsilon_0$ (unidades $\text{V/m}^2$)
2. $\nabla\cdot\mathbf{B} = 0$ (unidades $\text{T/m}$)
3. $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ (unidades $\text{V/m}^2 = \text{T/s}$)
4. $\nabla\times\mathbf{B} = \mu_0\mathbf{J} + \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ (unidades $\text{T/m}$)
em que $\mathbf{E}$ está em $\text{V/m}$, $\mathbf{B}$ em $\text{T}$, $\rho$ em $\text{C/m}^3$, $\mathbf{J}$ em $\text{A/m}^2$, $\varepsilon_0 = 8{,}854 \times 10^{-12}\text{ F/m}$ e $\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$. As coordenadas seguem um referencial cartesiano dextrógiro.

## Dedução

O sistema diferencial é internamente autoconsistente e impõe automaticamente duas leis de conservação fundamentais:
1. **Preservação da divergência magnética:** Tomando a divergência da lei de Faraday, obtém-se $\frac{\partial}{\partial t}(\nabla\cdot\mathbf{B}) = -\nabla\cdot(\nabla\times\mathbf{E}) \equiv 0$. Assim, se $\nabla\cdot\mathbf{B} = 0$ inicialmente em todos os pontos, a lei de Faraday garante $\nabla\cdot\mathbf{B} = 0$ para todos os tempos futuros.
2. **Conservação da carga:** Tomando a divergência da lei de Ampère-Maxwell, obtém-se $0 = \nabla\cdot(\nabla\times\mathbf{B}) = \mu_0\nabla\cdot\mathbf{J} + \mu_0\varepsilon_0\frac{\partial}{\partial t}(\nabla\cdot\mathbf{E})$. Substituindo $\nabla\cdot\mathbf{E} = \rho/\varepsilon_0$, recupera-se imediatamente a equação da continuidade $\nabla\cdot\mathbf{J} + \partial\rho/\partial t = 0$.

## Exemplo resolvido

Considere os campos candidatos $\mathbf{E}(x, t) = 60 x t\,\hat{\mathbf{y}}\text{ V/m}$ e $\mathbf{B}(x, y, z, t) = \bigl(a x\,\hat{\mathbf{x}} + 4 y\,\hat{\mathbf{y}} + B_z(t)\,\hat{\mathbf{z}}\bigr)\text{ T}$ (coordenadas em metros, $t$ em segundos). Determine a constante $a$ exigida por $\nabla\cdot\mathbf{B} = 0$ e encontre $\partial B_z/\partial t$ a partir da lei de Faraday.

1. Imponha $\nabla\cdot\mathbf{B} = 0$:
$$\frac{\partial(a x)}{\partial x} + \frac{\partial(4y)}{\partial y} + \frac{\partial B_z(t)}{\partial z} = a + 4 + 0 = 0 \implies a = -4\text{ T/m}.$$
2. Calcule $\nabla\times\mathbf{E}$ para $\mathbf{E} = (0, 60 x t, 0)$:
$$(\nabla\times\mathbf{E})_z = \frac{\partial E_y}{\partial x} - \frac{\partial E_x}{\partial y} = 60 t\text{ V/m}^2.$$
3. Aplique a lei de Faraday $\partial B_z/\partial t = -(\nabla\times\mathbf{E})_z = -60 t\text{ T/s}$.
Em $t = 2{,}0\text{ s}$, $\partial B_z/\partial t = -120\text{ T/s}$.
Verificação de unidades: $\text{V/m}^2 = (\text{Wb/s})/\text{m}^2 = \text{T/s}$.

## Casos limites e validade

- **Desacoplamento estático ($\partial/\partial t = 0$):** Igualando a zero todas as derivadas temporais, a eletrostática ($\nabla\cdot\mathbf{E} = \rho/\varepsilon_0, \nabla\times\mathbf{E} = \mathbf{0}$) se desacopla completamente da magnetostática ($\nabla\cdot\mathbf{B} = 0, \nabla\times\mathbf{B} = \mu_0\mathbf{J}$).
- **Fronteira da eletrodinâmica quântica (QED):** Em campos extremos próximos do limite de Schwinger ($E_S \sim 10^{18}\text{ V/m}$) ou em intensidades de fóton único, a polarização do vácuo e a quantização substituem os campos contínuos clássicos $\mathbf{E}, \mathbf{B}$.

### Erro comum

Tratar $\mathbf{E}$ e $\mathbf{B}$ como funções independentes que podem ser escolhidas arbitrariamente — todo campo eletromagnético físico deve satisfazer simultaneamente as quatro equações diferenciais acopladas, incluindo $\nabla\cdot\mathbf{B} = 0$ e o sinal exato de $-\partial\mathbf{B}/\partial t$.

## Conceitos relacionados

Esta aula se baseia na lei de Gauss para o fluxo elétrico, na lei de Faraday da indução eletromagnética e na corrente de deslocamento de Maxwell. Ela fornece a base para as equações de Maxwell na forma integral e em meios materiais, o vetor de Poynting e o balanço de energia eletromagnética, os potenciais eletrodinâmicos e o gauge de Lorenz e a equação da onda eletromagnética no vácuo.
