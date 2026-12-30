# Teorema do calor de Nernst e a terceira lei

A definição de Clausius $dS = \delta Q_{\text{rev}}/T$ determina apenas *diferenças* de entropia, deixando uma constante de integração arbitrária para cada substância. Walther Nernst descobriu, a partir da termoquímica de baixas temperaturas, que as variações de entropia entre fases em equilíbrio se anulam quando a temperatura tende ao zero absoluto. Max Planck fortaleceu esse resultado na terceira lei da termodinâmica: a entropia de um cristal perfeito com um único estado fundamental quântico tende a zero quando $T \to 0\text{ K}$, fixando uma escala absoluta de entropia e tornando o zero absoluto inatingível em um número finito de etapas.

## Leis de potência da capacidade térmica a baixas temperaturas

Para que a integral $S(T) = \int_0^T [C(T')/T']\,dT'$ convirja quando $T \to 0$, a capacidade térmica deve se anular no zero absoluto ($C(T) \to 0$). Cristais isolantes seguem a lei cúbica de Debye $C_V = a T^3$, o que dá
$$S(T) = \int_0^T \frac{a T'^3}{T'}\,dT' = \frac{1}{3}a T^3 = \frac{1}{3}C_V(T).$$
Metais acrescentam um termo eletrônico linear $C_V = \gamma T + \beta T^3$, que integra para $S(T) = \gamma T + \frac{1}{3}\beta T^3$.

## Integração da entropia absoluta a partir do zero absoluto

Definir $S(0) = 0$ permite medir a **entropia molar absoluta** de qualquer substância pura à temperatura $T$ por integração calorimétrica ao longo das faixas de aquecimento e das transições de fase:
$$S(T) = \int_0^{T_m} \frac{C_{P,\text{solid}}}{T'}\,dT' + \frac{\Delta H_{\text{fus}}}{T_m} + \int_{T_m}^{T} \frac{C_{P,\text{liq}}}{T'}\,dT'.$$

## Entropia residual e inatingibilidade do zero kelvin

Se um cristal desordenado (como gelo de água ou monóxido de carbono) se congela em $g$ microestados energeticamente equivalentes por molécula, ele retém uma **entropia molar residual** finita
$$S_0 = R \ln g.$$
Para qualquer sistema em equilíbrio que obedeça ao teorema de Nernst, todas as curvas de entropia $S(T, X)$ para diferentes campos externos $X$ convergem para o mesmo ponto em $T = 0$, tornando impossível resfriar um sistema até $T = 0$ em uma sequência finita de etapas isotérmicas e adiabáticas.

## Definição

A **terceira lei da termodinâmica (forma de Planck)** afirma que $\lim_{T \to 0^+} S(T, X) = 0$ para um sistema com estado fundamental não degenerado, e o **teorema do calor de Nernst** afirma que $\lim_{T \to 0^+} [S(T, X_2) - S(T, X_1)] = 0$ para qualquer parâmetro termodinâmico $X$ (como pressão ou campo magnético). Aqui $S$ e $C$ têm unidades SI $\text{J/K}$ (ou $\text{J/(mol}\cdot\text{K)}$) e $T$ está em $\text{K}$.

## Dedução

Suponha que um sistema termodinâmico tenha uma função de entropia suave $S(T, X)$ satisfazendo a condição de Nernst $\lim_{T \to 0} (\partial S / \partial X)_T = 0$. Pela definição de capacidade térmica a $X$ fixo, $S(T, X) - S(0, X) = \int_0^T [C_X(T')/T']\,dT'$. Como $S(T, X)$ deve permanecer finita em $T = 0$, $C_X(T)$ deve decair a zero mais rapidamente que $1/|\ln T|$ quando $T \to 0$; para uma lei de potência $C_X = A T^n$ com $n > 0$,
$$S(T) = \int_0^T A T'^{n-1}\,dT' = \frac{A}{n} T^n = \frac{C_X(T)}{n} \xrightarrow{T \to 0} 0.$$
Além disso, pela relação de Maxwell $(\partial V/\partial T)_P = -(\partial S/\partial P)_T$, o teorema de Nernst implica que o coeficiente de expansão térmica $\alpha_P = \frac{1}{V}(\partial V/\partial T)_P$ também deve se anular quando $T \to 0$.

## Exemplo resolvido

A temperaturas criogênicas abaixo de $10\text{ K}$, um cristal dielétrico tem capacidade térmica molar $C_V(T) = a T^3$ com $a = 2,40 \times 10^{-4}\text{ J/(mol}\cdot\text{K}^4)$. Encontre a entropia molar em $T = 5,0\text{ K}$. Calcule também a entropia molar residual de um cristal com $g = 2$ orientações congeladas por molécula ($R = 8,314\text{ J/(mol}\cdot\text{K)}$).

Integrando $C_V(T)/T$ de 0 a $5,0\text{ K}$:
$$S(5,0\text{ K}) = \frac{1}{3}a T^3 = \frac{1}{3}(2,40 \times 10^{-4})(5,0)^3 = (8,0 \times 10^{-5})(125) = 0,0100\text{ J/(mol}\cdot\text{K)}.$$
Verificação dimensional: $[\text{J/(mol}\cdot\text{K}^4)]\cdot\text{K}^3 = \text{J/(mol}\cdot\text{K)}$. Para uma degenerescência orientacional congelada dupla,
$$S_0 = R \ln 2 = 8,314 \times 0,69315 = 5,76\text{ J/(mol}\cdot\text{K)}.$$

## Casos limites e validade

Quando $T \to 0\text{ K}$, a fórmula clássica do gás ideal $S = n C_V \ln T + \text{const}$ diverge para $-\infty$, provando que nenhum gás ideal clássico pode sobreviver até o zero absoluto: a degenerescência quântica (Fermi-Dirac ou Bose-Einstein) assume o controle e força $C_V \to 0$. Em vidros e sistemas de spin temperados fora do equilíbrio, a entropia residual medida $S_0 > 0$ reflete uma parada cinética, e não uma violação da terceira lei para verdadeiros estados fundamentais.

### Erro comum

Supor que a fórmula clássica da entropia do gás ideal $S \propto \ln T$ se aplica até $T = 0\text{ K}$ leva a uma divergência não física para menos infinito. A terceira lei é fundamentalmente quântica e exige $C_V(T) \to 0$ quando $T \to 0$.

## Conceitos relacionados

Esta aula se baseia em Cálculo de entropia para gases ideais e misturas.
