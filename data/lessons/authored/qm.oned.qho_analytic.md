# Autofunções analíticas do oscilador harmônico quântico

Qualquer mínimo suave de energia potencial $V(x)$ é localmente quadrático em torno do equilíbrio: $V(x) \approx V(x_0) + \frac{1}{2}m\omega^2(x - x_0)^2$. Essa universalidade faz do oscilador harmônico quântico (OHQ) o modelo principal de vibrações moleculares, fônons em cristais, íons aprisionados e modos eletromagnéticos quantizados. Resolver a equação de Schrödinger independente do tempo (ESIT) por séries de potências de Frobenius força o truncamento em polinômios de Hermite $H_n(\xi)$ multiplicados por um envelope gaussiano, produzindo níveis de energia igualmente espaçados $E_n = (n + \frac{1}{2})\hbar\omega$ ($n = 0, 1, 2, \dots$) com energia de ponto zero irredutível $\frac{1}{2}\hbar\omega$.

## Escala de comprimento característica e ESIT adimensional

Definindo o comprimento do oscilador $x_0 = \sqrt{\hbar/(m\omega)}$ e $\xi = x/x_0$, a ESIT se escreve como $\psi''(\xi) + (\varepsilon - \xi^2)\psi(\xi) = 0$ com $\varepsilon = 2E/(\hbar\omega)$. Fatorando a gaussiana assintótica $e^{-\xi^2/2}$, resta a equação de Hermite $h'' - 2\xi h' + (\varepsilon - 1)h = 0$.

## Polinômios de Hermite, nós e paridade

A normalizabilidade força $\varepsilon - 1 = 2n$ ($n = 0, 1, 2, \dots$), reduzindo $h(\xi)$ ao $n$-ésimo polinômio de Hermite $H_n(\xi)$ ($H_0 = 1$, $H_1 = 2\xi$, $H_2 = 4\xi^2 - 2$, $H_3 = 8\xi^3 - 12\xi$). O autoestado $\psi_n$ tem paridade $(-1)^n$ e exatamente $n$ nós reais.

## Espectro igualmente espaçado e pontos de retorno

Cada par adjacente de níveis do OHQ é separado por $\Delta E = \hbar\omega$. Os pontos de retorno clássicos, onde $E_n = \frac{1}{2}m\omega^2 x_{\text{tp}}^2$, ficam em $x_{\text{tp}} = \pm x_0\sqrt{2n + 1}$; além de $|x| > x_{\text{tp}}$, as caudas gaussianas se estendem para a região classicamente proibida ($15,7\%$ da probabilidade do estado fundamental está fora de $\pm x_0$).

## Definição

Para $V(x) = \frac{1}{2}m\omega^2 x^2$ ($m > 0$ em $\mathrm{kg}$; $\omega > 0$ em $\mathrm{rad/s}$), tome $x_0 = \sqrt{\hbar/(m\omega)}$ ($\mathrm{m}$, dimensão $L$) e $\xi = x/x_0$. Para $n = 0, 1, 2, \dots$:
$$E_n = \left(n + \frac{1}{2}\right)\hbar\omega, \qquad \psi_n(x) = \frac{1}{\sqrt{2^n n!\sqrt{\pi}\,x_0}}\,H_n\!\left(\frac{x}{x_0}\right)e^{-x^2/(2x_0^2)},$$
$$x_{\text{tp},n} = x_0\sqrt{2n + 1}, \qquad \sigma_{x,n} = x_0\sqrt{n + \frac{1}{2}}.$$

## Dedução

Substitua $\psi(\xi) = h(\xi)e^{-\xi^2/2}$ em $\psi'' + (\varepsilon - \xi^2)\psi = 0$ para cancelar $\xi^2 h$, restando $h'' - 2\xi h' + (\varepsilon - 1)h = 0$. Expandindo $h(\xi) = \sum_{j=0}^\infty a_j \xi^j$, obtém-se a recorrência
$$a_{j+2} = \frac{2j + 1 - \varepsilon}{(j + 1)(j + 2)}\,a_j.$$
Uma série que não termina obedece $a_{j+2}/a_j \sim 2/j$ como $e^{+\xi^2}$, fazendo $\psi \sim e^{+\xi^2/2}$ divergir. O truncamento no grau $n$ exige $\varepsilon = 2n + 1$, fixando $E_n = (n + \frac{1}{2})\hbar\omega$ e produzindo $H_n(\xi)$.

## Exemplo resolvido

Uma molécula vibrante tem $\hbar\omega = 0,24\,\mathrm{eV}$ e $x_0 = 0,010\,\mathrm{nm}$. Encontre $E_0$, $E_4$, $x_{\text{tp},4}$ e $\sigma_{x,4}$.

1. Energias de ponto zero e $n = 4$: $E_0 = 0,5(0,24) = 0,12\,\mathrm{eV}$ e $E_4 = 4,5(0,24) = 1,08\,\mathrm{eV}$. Verificação de unidade: $\mathrm{eV}$.
2. Ponto de retorno: $x_{\text{tp},4} = 0,010\sqrt{2(4) + 1} = 0,030\,\mathrm{nm}$.
3. Dispersão de posição: $\sigma_{x,4} = 0,010\sqrt{4,5} \approx 0,0212\,\mathrm{nm}$.

## Casos limites e validade

Quando $n \to \infty$, o envelope de $|\psi_n|^2$ atinge máximos próximos de $\pm x_{\text{tp}}$, coincidindo com a densidade de permanência clássica $[\pi\sqrt{x_{\text{tp}}^2 - x^2}]^{-1}$. Quando $\hbar \to 0$, $E_0 \to 0$ e o espectro se torna contínuo. Ligações moleculares reais amolecem em grandes alongamentos (anarmonicidade de Morse), reduzindo os espaçamentos vibracionais elevados em direção à dissociação.

### Erro comum

Os estudantes frequentemente começam o índice do OHQ em $n = 1$ (como no poço infinito) ou fazem $E_0 = 0$. O oscilador harmônico começa em $n = 0$ com 0 nós e energia de ponto zero não nula $\frac{1}{2}\hbar\omega$.

## Conceitos relacionados

Esta aula se apoia em Poço quadrado infinito e energias quantizadas e Dinâmica do oscilador harmônico simples. Ela leva diretamente a Operadores de criação e aniquilação (escada).
