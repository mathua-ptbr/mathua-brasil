# Efeito Doppler acústico e relativístico

O movimento de uma fonte ou de um detector de ondas desloca a frequência observada em relação à frequência emitida. Para o som em um meio material como o ar, o meio define um referencial de repouso privilegiado, de modo que o movimento da fonte e o movimento do observador produzem deslocamentos distintos. Para ondas eletromagnéticas no vácuo, não existe meio e a invariância de Lorentz impõe uma única fórmula que depende apenas da velocidade relativa $\beta = u/c$, incluindo um deslocamento transversal por dilatação do tempo ausente na acústica. A medição de velocidade por radar, o ultrassom médico e a espectroscopia do redshift cosmológico dependem todos dessas fórmulas.

## Efeito Doppler acústico com referencial de repouso do meio

Seja $v$ a velocidade do som no meio, $v_o$ a velocidade do observador e $v_s$ a velocidade da fonte em relação ao meio. Mover a fonte comprime as frentes de onda para $\lambda' = (v - v_s)/f_s$, enquanto o movimento do observador altera a taxa de interceptação das cristas, resultando em $f_o = f_s (v \pm v_o)/(v \mp v_s)$. Os sinais superiores correspondem ao movimento que aproxima a fonte e o observador.

## Efeito Doppler longitudinal relativístico

Para a luz no vácuo com velocidade relativa $u = \beta c$ ($0 \le \beta < 1$), a dilatação do tempo atrasa o relógio da fonte por $\gamma = (1 - \beta^2)^{-1/2}$, enquanto o atraso de propagação da luz desloca os intervalos de chegada por $1 \pm \beta$. Combinando ambos, obtém-se $f_o = f_s\sqrt{(1 + \beta)/(1 - \beta)}$ para aproximação (desvio para o azul) e $f_o = f_s\sqrt{(1 - \beta)/(1 + \beta)}$ para afastamento (desvio para o vermelho).

## Efeito Doppler transversal e redshift cosmológico

Quando uma fonte relativística se move perpendicularmente à linha de visada no referencial do receptor, a acústica clássica prevê deslocamento nulo, enquanto a dilatação do tempo relativística reduz a frequência para $f_o = f_s/\gamma = f_s\sqrt{1 - \beta^2}$. Os astrônomos quantificam os deslocamentos longitudinais pelo redshift adimensional $z = (\lambda_o - \lambda_s)/\lambda_s = \sqrt{(1 + \beta)/(1 - \beta)} - 1$.

## Definição

Em um meio com velocidade $v > 0$ ($\mathrm{m/s}$, dimensão $L T^{-1}$), frequência da fonte $f_s$ ($\mathrm{Hz}$), velocidade da fonte $v_s < v$ e velocidade do observador $v_o$ ao longo da linha de visada, obtém-se $f_o = f_s(v + s_o v_o)/(v - s_s v_s)$, em que $s_o = +1$ ($s_s = +1$) indica movimento em direção ao parceiro. Para a luz no vácuo com afastamento $\beta = u/c \in (-1, 1)$:
$$f_o = f_s\sqrt{\frac{1 - \beta}{1 + \beta}}, \qquad f_{o,\perp} = f_s\sqrt{1 - \beta^2}, \qquad z = \frac{\lambda_o - \lambda_s}{\lambda_s}.$$

## Dedução

Uma fonte acústica que se aproxima emite cristas a cada $T_s = 1/f_s$, comprimindo o comprimento de onda para $\lambda' = (v - v_s)T_s$. Um observador que se aproxima intercepta as cristas à velocidade $v + v_o$, resultando em $f_o = (v + v_o)/\lambda' = f_s(v + v_o)/(v - v_s)$. Para a luz de uma fonte que se afasta a $\beta c$, os intervalos de emissão no laboratório dilatam-se para $\gamma T_s$ e o afastamento acrescenta um atraso de propagação $\beta\gamma T_s$:
$$T_o = (1 + \beta)\gamma T_s = \sqrt{\frac{1 + \beta}{1 - \beta}}\,T_s \implies f_o = f_s\sqrt{\frac{1 - \beta}{1 + \beta}}.$$

## Exemplo resolvido

1. Acústico: uma sirene ($f_s = 680\,\mathrm{Hz}$) se aproxima de um ouvinte parado a $v_s = 34\,\mathrm{m/s}$ no ar ($v = 340\,\mathrm{m/s}$):
$$f_o = 680\cdot\frac{340}{340 - 34} = 680\cdot\frac{10}{9} \approx 755,56\,\mathrm{Hz}.$$
Verificação de unidades: $(\mathrm{m/s})/(\mathrm{m/s})$ é adimensional, restando $\mathrm{Hz}$.
2. Relativístico: uma galáxia se afasta a $\beta = 0,6$ emitindo $f_s = 500\,\mathrm{THz}$:
$$f_o = 500\sqrt{\frac{1 - 0,6}{1 + 0,6}} = 500\sqrt{0,25} = 250\,\mathrm{THz}, \qquad z = \frac{f_s}{f_o} - 1 = 1,00.$$

## Casos limites e validade

Para $\beta \ll 1$, $\sqrt{(1 - \beta)/(1 + \beta)} = 1 - \beta + \frac{1}{2}\beta^2 + \dots$ coincide com a fórmula acústica de baixa velocidade em primeira ordem, mas difere em $\mathcal{O}(\beta^2)$ por causa da dilatação do tempo. Na acústica, $v_s \to v$ faz o denominador se anular e forma um cone de choque de Mach não linear. Quando $\beta \to 1$ no vácuo, $f_o \to 0$ (redshift infinito).

### Erro comum

Os estudantes frequentemente trocam os sinais no denominador acústico ou aplicam a fórmula acústica $f_s/(1 - v/c)$ à luz. O movimento de aproximação sempre aumenta a frequência (numerador maior, denominador menor), enquanto a luz no vácuo sempre obedece à lei simétrica relativística da raiz quadrada.

## Conceitos relacionados

Esta aula se baseia em Ondas viajantes e a equação de onda linear e em Relatividade especial e transformações de Lorentz.
