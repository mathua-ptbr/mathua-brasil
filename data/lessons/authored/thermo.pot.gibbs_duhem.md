# Extensividade e a relação de Gibbs-Duhem

Dobrar o tamanho de um sistema homogêneo a temperatura e pressão fixas dobra sua energia, entropia, volume e contagens de partículas, mantendo $T$, $P$ e $\mu$ inalterados. Essa simetria de escala — a extensividade — tem uma consequência matemática profunda: as variáveis intensivas $(T, P, \mu_1, \dots, \mu_c)$ não são todas independentes. A **relação de Gibbs-Duhem** liga seus diferenciais de forma rígida, reduzindo em uma unidade o número de graus de liberdade intensivos independentes e permitindo calcular a variação do potencial químico de um componente a partir da de outro.

## Relação de extensividade de Euler para a energia interna e a energia de Gibbs

Como $U(\lambda S, \lambda V, \lambda N_1, \dots, \lambda N_c) = \lambda U(S, V, N_1, \dots, N_c)$ é homogênea de grau 1, o teorema de Euler fornece
$$U = TS - PV + \sum_{i=1}^c \mu_i N_i.$$
Reorganizando $G = U + PV - TS$, revela-se imediatamente que a energia livre de Gibbs é puramente a soma dos potenciais químicos ponderados pelos números de partículas:
$$G = \sum_{i=1}^c \mu_i N_i, \qquad \mu = \frac{G}{N}\text{ (substância pura)}.$$

## Restrição diferencial de Gibbs-Duhem a T e P constantes

Diferenciando a relação de Euler e subtraindo a identidade fundamental $dU = T\,dS - P\,dV + \sum_i \mu_i\,dN_i$, obtém-se a **relação de Gibbs-Duhem**:
$$S\,dT - V\,dP + \sum_{i=1}^c N_i\,d\mu_i = 0.$$
Assim, no máximo $c + 1$ das $c + 2$ variáveis intensivas $(T, P, \mu_1, \dots, \mu_c)$ podem variar independentemente em uma única fase.

## Deslocamentos acoplados do potencial químico em misturas binárias

A $T$ e $P$ constantes ($dT = dP = 0$), dividindo pelo número total de mols $N$, obtém-se $\sum_i x_i\,d\mu_i = 0$. Para uma mistura de dois componentes com frações molares $x_1$ e $x_2 = 1 - x_1$,
$$x_1\,d\mu_1 + x_2\,d\mu_2 = 0 \implies d\mu_2 = -\frac{x_1}{x_2}\,d\mu_1.$$
Para uma substância pura ($c = 1$), Gibbs-Duhem torna-se $d\mu = -s\,dT + v\,dP$, em que $s = S/n$ e $v = V/n$ são a entropia molar e o volume molar.

## Definição

Uma função termodinâmica $f$ é **extensiva** se $f(\lambda \mathbf{X}) = \lambda f(\mathbf{X})$ para todo $\lambda > 0$. A **equação de Gibbs-Duhem** $S\,dT - V\,dP + \sum_i n_i\,d\mu_i = 0$ equilibra termos em joules ($\text{J}$), com $s = S/n$ em $\text{J/(mol}\cdot\text{K)}$, $v = V/n$ em $\text{m}^3/\text{mol}$ e $x_i = n_i/n_{\text{tot}}$ adimensional.

## Dedução

Diferencie a identidade de extensividade $U(\lambda S, \lambda V, \lambda N_1, \dots, \lambda N_c) = \lambda U(S, V, N_1, \dots, N_c)$ em relação a $\lambda$ e faça $\lambda = 1$:
$$\left(\frac{\partial U}{\partial S}\right) S + \left(\frac{\partial U}{\partial V}\right) V + \sum_i \left(\frac{\partial U}{\partial N_i}\right) N_i = U \implies TS - PV + \sum_i \mu_i N_i = U.$$
Tome a diferencial total de ambos os lados:
$$dU = T\,dS + S\,dT - P\,dV - V\,dP + \sum_i \mu_i\,dN_i + \sum_i N_i\,d\mu_i.$$
Subtraia a identidade termodinâmica fundamental $dU = T\,dS - P\,dV + \sum_i \mu_i\,dN_i$; todos os termos $dS$, $dV$ e $dN_i$ se cancelam, restando $S\,dT - V\,dP + \sum_i N_i\,d\mu_i = 0$.

## Exemplo resolvido

Em uma mistura líquida binária a $T = 300\text{ K}$ e $P = 100\text{ kPa}$ constantes, o componente 1 tem fração molar $x_1 = 0.25$ e o componente 2 tem $x_2 = 0.75$. Uma pequena mudança de composição aumenta $\mu_1$ em $\Delta \mu_1 = +180\text{ J/mol}$. Encontre $\Delta \mu_2$.

Aplique a relação de Gibbs-Duhem a $T$ e $P$ constantes $x_1 \Delta \mu_1 + x_2 \Delta \mu_2 = 0$:
$$\Delta \mu_2 = -\frac{x_1}{x_2}\Delta \mu_1 = -\frac{0.25}{0.75}(+180\text{ J/mol}) = -\frac{1}{3}(180\text{ J/mol}) = -60\text{ J/mol}.$$
Verificação dimensional: as frações molares são adimensionais, restando $\text{J/mol}$. Como os dois componentes variam em direções opostas, $x_1 \Delta \mu_1 + x_2 \Delta \mu_2 = 0.25(180) + 0.75(-60) = 45 - 45 = 0$.

## Casos-limite e validade

No limite de soluto diluído $x_1 \to 0$ ($x_2 \to 1$), uma mudança na concentração do soluto altera fortemente $\mu_1 \sim RT \ln x_1$, enquanto $\Delta \mu_2 \approx -x_1 \Delta \mu_1 \to 0$, o que fornece a lei de Raoult para o solvente a partir da lei de Henry para o soluto. Para gotículas nanoscópicas ou corpos autogravitantes, em que a energia de superfície ($\propto N^{2/3}$) ou a energia gravitacional de longo alcance ($\propto N^2$) não é desprezível, $U$ deixa de ser homogênea de grau 1 e a equação padrão de Gibbs-Duhem exige correções de tensão superficial ou de campo.

### Erro comum

Escrever $U = TS - PV + \mu N$ e esquecer que se trata de uma relação *integrada* proveniente da extensividade pode tentar os estudantes a descartar $S\,dT - V\,dP + N\,d\mu$ ao diferenciar $U$. Na verdade, é precisamente o anulamento dessa combinação extra que produz a restrição de Gibbs-Duhem.

## Conceitos relacionados

Esta aula se apoia em Potencial químico e equilíbrio difusivo. Ela prepara diretamente para Coexistência de fases e regra das fases de Gibbs.
