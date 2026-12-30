# Energia potencial eletrostática e densidade de energia do campo

Montar uma configuração de cargas a partir de peças infinitamente separadas exige trabalho mecânico contra as forças eletrostáticas. Esse trabalho é armazenado de forma reversível como energia potencial eletrostática $U$, que pode ser recuperada como energia cinética se as cargas forem liberadas. Notavelmente, essa energia de montagem admite uma segunda interpretação, completamente local: ela é igual à integral de volume de uma densidade de energia $u_E = \frac{1}{2}\varepsilon_0 E^2$ distribuída por todo lugar onde o campo elétrico é não nulo. Encarar a energia como armazenada no próprio campo torna-se indispensável na eletrodinâmica, em que ondas eletromagnéticas transportam energia através do espaço vazio, longe de suas fontes.

## Energia de montagem de cargas puntiformes discretas

Trazer $N$ cargas puntiformes $q_1, \dots, q_N$ do infinito até as posições $\mathbf{r}_1, \dots, \mathbf{r}_N$ armazena energia potencial eletrostática total
$$U = \frac{1}{2}\sum_{i=1}^N \sum_{j \neq i} \frac{k_e q_i q_j}{r_{ij}} = \sum_{1 \le i < j \le N} \frac{k_e q_i q_j}{r_{ij}},$$
em que $r_{ij} = |\mathbf{r}_i - \mathbf{r}_j|$. Cada par não ordenado aparece exatamente uma vez, evitando a contagem dupla e omitindo as autoenergias infinitas das cargas puntiformes ($i = j$).

## Densidade de energia do campo eletrostático no vácuo

Para qualquer distribuição contínua de carga, a energia eletrostática total armazenada é igual à integral da densidade de energia local sobre todo o espaço:
$$u_E = \frac{1}{2}\varepsilon_0 E^2, \qquad U = \int_{\text{todo o espaço}} \frac{1}{2}\varepsilon_0 E^2\,d\tau.$$
Como $E^2 \ge 0$, a densidade de energia do campo é estritamente não negativa em todo lugar; dobrar o campo elétrico quadruplica a energia armazenada por unidade de volume.

## Energia total do campo em uma região de campo uniforme ou em uma casca carregada

Dentro de um volume $\mathcal{V}$ com campo elétrico uniforme $E$, a energia de campo armazenada é $U = \frac{1}{2}\varepsilon_0 E^2 \mathcal{V}$. Para uma casca esférica condutora fina de raio $R$ com carga total $Q$, o campo se anula para $r < R$ e é igual a $Q/(4\pi\varepsilon_0 r^2)$ para $r > R$; integrando $u_E$ de $r = R$ até $\infty$, obtém-se
$$U = \frac{k_e Q^2}{2R} = \frac{Q^2}{8\pi\varepsilon_0 R}.$$

## Definição

A energia potencial eletrostática $U$ é o trabalho externo quase estático total necessário para montar uma configuração de cargas a partir de uma separação mútua infinita, medida em joules ($\text{J} = \text{kg}\cdot\text{m}^2/\text{s}^2$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}$). A densidade de energia do campo elétrico $u_E = \frac{1}{2}\varepsilon_0 |\mathbf{E}|^2$ tem unidade SI joule por metro cúbico ($\text{J/m}^3$, dimensão $\text{M}\cdot\text{L}^{-1}\cdot\text{T}^{-2}$). Convenção de sinal: $U > 0$ para montagens com repulsão resultante (cargas de mesmo sinal aproximadas) e $U < 0$ para montagens ligadas por atração (cargas de sinais opostos aproximadas).

## Dedução

Para uma distribuição contínua de carga $\rho(\mathbf{r})$ com potencial $V(\mathbf{r})$, montar a carga de forma incremental fornece $U = \frac{1}{2}\int \rho V\,d\tau$. Substitua a lei de Gauss $\rho = \varepsilon_0 \nabla \cdot \mathbf{E}$ e aplique a regra do produto $\nabla \cdot (V\mathbf{E}) = (\nabla V)\cdot\mathbf{E} + V(\nabla\cdot\mathbf{E})$ sobre uma esfera grande $\Omega$ de raio $R$ com fronteira $\partial\Omega$:
$$U = \frac{\varepsilon_0}{2}\int_\Omega V(\nabla \cdot \mathbf{E})\,d\tau = \frac{\varepsilon_0}{2}\oint_{\partial\Omega} V\mathbf{E}\cdot d\mathbf{A} - \frac{\varepsilon_0}{2}\int_\Omega (\nabla V)\cdot\mathbf{E}\,d\tau.$$
Usando $\mathbf{E} = -\nabla V$, o termo de volume torna-se $+\frac{\varepsilon_0}{2}\int_\Omega E^2\,d\tau$. Para qualquer distribuição localizada, $V \sim 1/R$, $E \sim 1/R^2$ e $dA \sim R^2$, de modo que a integral de fronteira decai como $1/R \to 0$ quando $R \to \infty$. Assim, $U = \frac{1}{2}\varepsilon_0 \int_{\text{todo o espaço}} E^2\,d\tau$.

## Exemplo resolvido

Três cargas puntiformes $q_1 = +2\,\mu\text{C}$, $q_2 = +3\,\mu\text{C}$ e $q_3 = -4\,\mu\text{C}$ são colocadas nos vértices de um triângulo equilátero de lado $a = 0{,}30\text{ m}$. Encontre a energia total de montagem $U$ usando $k_e = 9 \times 10^9\text{ N}\cdot\text{m}^2/\text{C}^2$.

1. Some sobre os três pares distintos $(1,2)$, $(1,3)$ e $(2,3)$:
$$q_1 q_2 + q_1 q_3 + q_2 q_3 = \bigl((2)(3) + (2)(-4) + (3)(-4)\bigr)\times 10^{-12}\text{ C}^2 = (6 - 8 - 12)\times 10^{-12} = -14 \times 10^{-12}\text{ C}^2.$$
2. Multiplique por $k_e / a$:
$$U = \frac{(9 \times 10^9)(-14 \times 10^{-12})}{0{,}30} = \frac{-0{,}126}{0{,}30} = -0{,}42\text{ J}.$$
Verificação de unidades: $(\text{N}\cdot\text{m}^2/\text{C}^2)\cdot\text{C}^2/\text{m} = \text{N}\cdot\text{m} = \text{J}$. O sinal negativo mostra que trabalho líquido é extraído à medida que as cargas se aproximam.

## Casos limites e validade

- **Divergência da autoenergia de carga puntiforme ($R \to 0$):** Em $U = k_e Q^2/(2R)$, encolher uma casca carregada até um ponto matemático leva $U \to \infty$. Assim, a integral contínua $\int \frac{1}{2}\varepsilon_0 E^2\,d\tau$ é estritamente positiva e inclui a autoenergia, enquanto a soma discreta sobre pares omite a autoenergia e pode ser negativa.
- **Não aditividade da superposição:** Como $u_E \propto |\mathbf{E}_1 + \mathbf{E}_2|^2 = E_1^2 + E_2^2 + 2\mathbf{E}_1\cdot\mathbf{E}_2$, a energia eletrostática NÃO se superpõe linearmente; o termo cruzado $\varepsilon_0 \int \mathbf{E}_1\cdot\mathbf{E}_2\,d\tau$ é precisamente a energia de interação mútua.

### Erro comum

Contar pares em duplicidade ao calcular $U = \sum_{i<j} k_e q_i q_j / r_{ij}$ por esquecer o fator $\frac{1}{2}$ em $\frac{1}{2}\sum_i q_i V_i$, ou supor que a energia de campo de dois campos sobrepostos é igual a $U_1 + U_2$ sem o termo cruzado.

## Conceitos relacionados

Esta aula se apoia em Potencial elétrico e campos eletrostáticos conservativos e em Trabalho mecânico e o teorema trabalho-energia. Ela fornece a base para Capacitância e associações de capacitores e para Vetor de Poynting e balanço de energia eletromagnética.
