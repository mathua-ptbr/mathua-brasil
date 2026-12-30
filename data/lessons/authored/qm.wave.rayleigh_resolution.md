# Aberturas circulares e o critério de resolução de Rayleigh

Toda objetiva de telescópio, lente de microscópio, íris de câmera e pupila humana é uma abertura circular finita. A difração impede que mesmo uma lente perfeita focalize uma estrela pontual distante em um ponto matemático; em vez disso, forma um disco de Airy central brilhante cercado por anéis concêntricos tênues. Quando duas fontes pontuais estão muito próximas em ângulo, seus discos de Airy se fundem até se tornarem indistinguíveis. O critério de Lord Rayleigh declara que duas fontes pontuais incoerentes de igual brilho estão apenas resolvidas quando o pico central de um disco de Airy cai sobre o primeiro anel escuro do outro.

## Disco de Airy e anéis de difração circulares

A transformada de Fraunhofer 2D de uma pupila circular de diâmetro $D$ fornece $I(\theta) = I_0[2 J_1(x)/x]^2$ com $x = (\pi D\sin\theta)/\lambda$ e função de Bessel de primeira ordem $J_1$. O menor zero positivo $x_1 \approx 3{,}8317$ posiciona o primeiro anel escuro em $\sin\theta_1 = (x_1/\pi)(\lambda/D) \approx 1{,}22\,\lambda/D$.

## Limite de resolução angular de Rayleigh

O critério de Rayleigh fixa a separação mínima resolvível para pequenos ângulos em $\theta_{\min} = 1{,}22\,\lambda/D$ ($\mathrm{rad}$). À distância $L$, a separação linear mínima resolvível é $s_{\min} = L\theta_{\min} = 1{,}22\,\lambda L/D$. Uma resolução mais fina exige maior diâmetro $D$ ou menor comprimento de onda $\lambda$.

## Abertura numérica do microscópio e limite de Abbe

Para uma objetiva de microscópio que coleta luz em um semiângulo $\alpha$ em um índice de refração $n$, a abertura numérica é $\mathrm{NA} = n\sin\alpha$ e a resolução lateral é $d_{\min} = 0{,}61\,\lambda/\mathrm{NA}$. A imersão em óleo eleva $n$ de 1,0 para $\approx 1{,}5$, reduzindo $d_{\min}$ proporcionalmente.

## Definição

Para uma abertura circular de diâmetro $D > 0$ ($\mathrm{m}$, dimensão $L$) e comprimento de onda $\lambda > 0$ ($\mathrm{m}$), defina $x = (\pi D\sin\theta)/\lambda$. O padrão de Airy e os limites de resolução de Rayleigh para pequenos ângulos ($\theta_{\min}$ em $\mathrm{rad}$, $s_{\min}, d_{\min}$ em $\mathrm{m}$) são
$$I(\theta) = I_0\left[\frac{2 J_1(x)}{x}\right]^2, \qquad \theta_{\min} = 1{,}22\,\frac{\lambda}{D}, \qquad s_{\min} = 1{,}22\,\frac{\lambda L}{D}, \qquad d_{\min} = \frac{0{,}61\,\lambda}{\mathrm{NA}}.$$

## Dedução

Em coordenadas polares $(\rho, \phi)$ ($0 \le \rho \le D/2$), $E(\theta) = \frac{E_0}{\pi(D/2)^2}\int_0^{D/2}\rho\,\mathrm{d}\rho\int_0^{2\pi} e^{-i k\rho\sin\theta\cos\phi}\,\mathrm{d}\phi$. Usando $\int_0^{2\pi} e^{-iu\cos\phi}\,\mathrm{d}\phi = 2\pi J_0(u)$ e $\int_0^x u J_0(u)\,\mathrm{d}u = x J_1(x)$ ($x = \pi D\sin\theta/\lambda$), obtém-se $I(\theta) = I_0[2 J_1(x)/x]^2$. O primeiro zero $x_1 = 3{,}8317$ fornece $\sin\theta_1 \approx 1{,}22\,\lambda/D$.

## Exemplo resolvido

Um telescópio espacial ($D = 2{,}44\,\mathrm{m}$) observa luz de $\lambda = 500\,\mathrm{nm}$ de uma estrela binária a uma distância $L = 4{,}0 \times 10^{16}\,\mathrm{m}$. Determine $\theta_{\min}$ e $s_{\min}$.

1. Resolução angular ($\lambda = 5{,}0 \times 10^{-7}\,\mathrm{m}$):
$$\theta_{\min} = 1{,}22\cdot\frac{5{,}0 \times 10^{-7}}{2{,}44} = 2{,}5 \times 10^{-7}\,\mathrm{rad}.$$
Verificação de unidades: $\mathrm{m}/\mathrm{m}$ resulta em radianos adimensionais.
2. Separação linear: $s_{\min} = L\theta_{\min} = (4{,}0 \times 10^{16}\,\mathrm{m})(2{,}5 \times 10^{-7}) = 1{,}0 \times 10^{10}\,\mathrm{m}$.

## Casos limites e validade

Quando $\lambda/D \to 0$, $\theta_{\min} \to 0$ recupera a imagem pontual ideal da óptica geométrica. O limite de Rayleigh pressupõe óptica livre de aberrações e fontes pontuais incoerentes de igual brilho; a turbulência atmosférica limita telescópios terrestres bem acima de $1{,}22\,\lambda/D$ sem óptica adaptativa, enquanto a super-resolução por fluorescência não linear contorna os limites de difração lineares.

### Erro comum

Os estudantes frequentemente omitem o fator circular de Bessel 1,22 (usando a fórmula da fenda retangular $\lambda/D$) ou tratam $\theta_{\min} = 1{,}22\,\lambda/D$ como graus em vez de radianos ao multiplicar pela distância alvo $L$.

## Conceitos relacionados

Esta aula se baseia na difração de Fraunhofer por fenda simples e rede de difração e faz paralelo com a localização transversal na relação de incerteza posição-momento de Heisenberg.
