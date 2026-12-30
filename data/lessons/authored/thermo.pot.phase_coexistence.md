# Coexistência de fases e regra das fases de Gibbs

Gelo, água líquida e vapor podem coexistir em um único recipiente selado a exatamente uma temperatura e pressão — o ponto triplo —, enquanto líquido e vapor coexistem ao longo de toda uma curva de pontos de ebulição. A **regra das fases de Gibbs** explica por que essa estrutura geométrica aparece em toda a química e ciência dos materiais, comparando o número de variáveis intensivas com as restrições de igualdade do equilíbrio térmico, mecânico e difusivo. Dentro de uma região de coexistência, a **regra da alavanca** determina as proporções exatas das fases a partir da densidade ou composição global.

## Graus de liberdade da regra das fases de Gibbs

Para um sistema termodinâmico sem reações com $C$ componentes químicos independentes distribuídos entre $\Phi$ fases em coexistência, o número de parâmetros intensivos independentes (a **variância** ou graus de liberdade $F$) é
$$F = C - \Phi + 2.$$
Para uma substância pura ($C = 1$): uma fase ($\Phi = 1$) dá $F = 2$ (uma área no plano $P$-$T$), duas fases ($\Phi = 2$) dão $F = 1$ (uma curva de coexistência $P(T)$) e três fases ($\Phi = 3$) dão $F = 0$ (um ponto triplo isolado). Quatro fases não podem coexistir em equilíbrio para $C = 1$, pois $F \ge 0$.

## Igualdade dos potenciais químicos entre fases em coexistência

Duas fases $\alpha$ e $\beta$ coexistem em equilíbrio estável quando suas forças motrizes intensivas se igualam através da interface:
$$T^{\alpha} = T^{\beta}, \qquad P^{\alpha} = P^{\beta}, \qquad \mu_i^{\alpha} = \mu_i^{\beta}\quad (i = 1, \dots, C).$$
Fora da coexistência, a fase termodinamicamente estável de uma substância pura é aquela com potencial químico estritamente menor $\mu(T, P) = G/n$.

## Regra da alavanca para misturas bifásicas

Dentro de uma região bifásica líquido-vapor a $(T, P)$ fixos, qualquer volume molar global $v$ entre o líquido saturado $v_L$ e o vapor saturado $v_V$ se divide em fração de vapor $f_V$ e fração de líquido $f_L = 1 - f_V$ obedecendo a $v = f_L v_L + f_V v_V$:
$$f_V = \frac{v - v_L}{v_V - v_L}, \qquad f_L = \frac{v_V - v}{v_V - v_L}.$$

## Definição

Na **regra das fases de Gibbs** $F = C - \Phi + 2$, $C$ é o número de componentes químicos independentes, $\Phi$ é o número de fases homogêneas distintas em equilíbrio e $F \ge 0$ é o número de graus de liberdade intensivos independentes (todos inteiros adimensionais). Na **regra da alavanca**, $f_V, f_L \in [0, 1]$ são frações molares ou mássicas adimensionais.

## Dedução

Cada uma das $\Phi$ fases é caracterizada por $T$, $P$ e $C - 1$ frações molares independentes (já que $\sum_{i=1}^C x_i^{\alpha} = 1$). Atenção: se todas as fases compartilham o mesmo $T$ e $P$ (equilíbrio térmico e mecânico), restam $2 + \Phi(C - 1)$ variáveis intensivas totais. O equilíbrio difusivo exige a igualdade dos potenciais químicos entre todas as $\Phi$ fases para cada componente $i$: $\mu_i^{(1)} = \mu_i^{(2)} = \dots = \mu_i^{(\Phi)}$, fornecendo $C(\Phi - 1)$ equações independentes. Subtraindo as restrições das variáveis, obtém-se
$$F = [2 + \Phi(C - 1)] - C(\Phi - 1) = 2 + \Phi C - \Phi - C\Phi + C = C - \Phi + 2.$$
Se $r$ reações químicas independentes se equilibram entre as espécies, cada reação acrescenta uma restrição $\sum_i \nu_i \mu_i = 0$, reduzindo $C$ para $C_{\text{eff}} = C - r$.

## Exemplo resolvido

Primeiro, encontre os graus de liberdade $F$ para uma liga binária ($C = 2$) com três fases sólidas e líquidas em coexistência ($\Phi = 3$). Segundo, um tanque selado a $373\text{ K}$ contém água saturada com volume específico global $v = 0{,}420\text{ m}^3/\text{kg}$, onde $v_L = 0{,}001\text{ m}^3/\text{kg}$ e $v_V = 1{,}677\text{ m}^3/\text{kg}$. Encontre a fração mássica de vapor $f_V$.

Pela regra das fases de Gibbs:
$$F = C - \Phi + 2 = 2 - 3 + 2 = 1.$$
Assim, a pressão ou a temperatura (mas não ambas independentemente) pode ser variada mantendo a coexistência trifásica. Pela regra da alavanca:
$$f_V = \frac{v - v_L}{v_V - v_L} = \frac{0{,}420 - 0{,}001}{1{,}677 - 0{,}001} = \frac{0{,}419}{1{,}676} = 0{,}250.$$
Verificação dimensional: $(\text{m}^3/\text{kg})/(\text{m}^3/\text{kg}) = 1$, resultando em $25{,}0\%$ de vapor e $75{,}0\%$ de líquido em massa.

## Casos limites e validade

Quando $v \to v_L$, a regra da alavanca dá $f_V \to 0$ (tudo líquido); quando $v \to v_V$, $f_V \to 1$ (tudo vapor). Quando a pressão é fixada externamente (diagramas de fases condensadas a $P = 1\text{ atm}$), um grau de liberdade é consumido, resultando na regra das fases condensada $F' = C - \Phi + 1$. Se campos externos adicionais, como campo magnético $B$ ou campo elétrico $E$, afetarem a estabilidade das fases, a constante 2 aumenta pelo número de campos intensivos extras.

### Erro comum

Usar o número *total* de espécies químicas em vez dos componentes *independentes* quando ocorrem reações fornece a variância $F$ errada. Para $\text{CaCO}_3(s) \rightleftharpoons \text{CaO}(s) + \text{CO}_2(g)$, há 3 espécies menos 1 reação de equilíbrio, então $C = 2$ e $\Phi = 3$, resultando em $F = 2 - 3 + 2 = 1$ (uma pressão de equilíbrio de $\text{CO}_2$ única para cada $T$).

## Conceitos relacionados

Esta aula se baseia em Extensividade e na relação de Gibbs-Duhem. Ela leva diretamente à inclinação de coexistência de Clausius-Clapeyron.
