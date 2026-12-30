# Decomposição de Reynolds e tensão de Reynolds

O escoamento turbulento é não estacionário e tridimensional mesmo em um sentido médio estatisticamente estacionário. A decomposição de Reynolds separa a velocidade e a pressão instantâneas em uma média temporal ou de conjunto e uma parte flutuante. A média das equações de Navier-Stokes produz as equações médias de Reynolds, nas quais as correlações das velocidades flutuantes aparecem como tensões de Reynolds que transportam o momento médio. A intensidade de turbulência, a tensão de cisalhamento de Reynolds e a energia cinética turbulenta são as principais estatísticas de ponto único usadas para caracterizar a turbulência e fechar modelos de turbulência.

## Decomposição de Reynolds e intensidade de turbulência

A decomposição de Reynolds escreve a velocidade instantânea como $u = \bar u + u'$ com $\overline{u'} = 0$. A flutuação quadrática média é $u_{\mathrm{rms}} = \sqrt{\overline{u'^2}}$ e a intensidade de turbulência é $Tu = 100\,u_{\mathrm{rms}}/U$ em porcentagem. Equivalentemente, $u_{\mathrm{rms}} = U\,Tu/100$. Com velocidade média $U = 10\text{ m/s}$ e intensidade de turbulência $Tu = 5,0\%$, $u_{\mathrm{rms}} = 10(5,0/100) = 0,50\text{ m/s}$. Para uma única componente de velocidade, uma flutuação senoidal $u' = \hat u\sin(\omega t)$ tem valor rms $\hat u/\sqrt{2}$, e não sua amplitude de pico, porque na maior parte do tempo a flutuação é menor que seu máximo.

## Tensão de cisalhamento de Reynolds a partir da covariância das velocidades

A média da equação de momento produz o tensor de tensões de Reynolds $\tau_{ij}^{\mathrm{turb}} = -\rho\overline{u'_i u'_j}$. As componentes fora da diagonal representam o transporte turbulento de momento; para o cisalhamento x-y a magnitude é $\rho|\overline{u'v'}|$. A covariância pode ser escrita como $\overline{u'v'} = R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}}$, onde $R_{uv}$ é o coeficiente de correlação entre $-1$ e 1. Com densidade $\rho = 1,2\text{ kg/m}^3$, $u_{\mathrm{rms}} = 0,50\text{ m/s}$, $v_{\mathrm{rms}} = 0,30\text{ m/s}$ e $R_{uv} = 0,40$, a magnitude da tensão de cisalhamento de Reynolds é
$$\rho R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}} = 1,2(0,40)(0,50)(0,30) = 0,072\text{ Pa}.$$
Em uma camada limite, o sinal de $-\rho\overline{u'v'}$ fornece a tensão de cisalhamento aparente que equilibra o momento médio e aumenta o arrasto na parede.

## Energia cinética turbulenta por unidade de massa

A energia cinética turbulenta por unidade de massa é metade da soma das médias dos quadrados das flutuações de velocidade:
$$k = \frac{1}{2}\left(\overline{u'^2} + \overline{v'^2} + \overline{w'^2}\right).$$
Com valores rms das componentes $0,50\text{ m/s}$, $0,30\text{ m/s}$ e $0,20\text{ m/s}$, $k = \frac{1}{2}(0,25 + 0,09 + 0,04) = 0,190\text{ m}^2/\text{s}^2$. Esta é a energia cinética média por massa contida nas flutuações turbulentas; ela é dissipada em energia interna pela viscosidade na escala de Kolmogorov e produzida pelo cisalhamento médio. A medida comum $k^{1/2}/U$ é uma intensidade de turbulência alternativa que inclui as três componentes, enquanto a intensidade de turbulência de uma componente usa apenas uma componente rms. A turbulência anisotrópica tem componentes rms desiguais; em uma camada limite a flutuação na direção do escoamento é tipicamente a maior e a flutuação normal à parede a menor.

## Definições e equações governantes

Seja a velocidade instantânea $\mathbf{u}(\mathbf{x},t) = \bar{\mathbf{u}}(\mathbf{x}) + \mathbf{u}'(\mathbf{x},t)$ e a pressão $p = \bar p + p'$, onde a barra superior denota uma média temporal em ponto fixo em escoamento estatisticamente estacionário. A média da equação da continuidade incompressível fornece $\nabla\cdot\bar{\mathbf{u}} = 0$ e $\nabla\cdot\mathbf{u}' = 0$. A média do termo convectivo não linear fornece $\overline{u_j\partial_j u_i} = \bar u_j\partial_j\bar u_i + \partial_j\overline{u'_i u'_j}$ porque os termos cruzados $\overline{\bar u_j u'_i}$ e $\overline{u'_j \bar u_i}$ se anulam e $\overline{u'_j\partial_j u'_i} = \partial_j\overline{u'_i u'_j}$ pela regra do produto mais a continuidade. A equação de momento de Navier-Stokes média de Reynolds, portanto, é $\rho\bar u_j\partial_j\bar u_i = -\partial_i\bar p + \mu\nabla^2\bar u_i + \rho\partial_j(-\overline{u'_i u'_j}) + f_i$. O tensor $-\rho\overline{u'_i u'_j}$ é a tensão de Reynolds, simétrico com três tensões normais e três tensões de cisalhamento. A metade do traço vezes a densidade fornece a energia cinética turbulenta por volume $\rho k$. As tensões de Reynolds não são propriedades do material; elas dependem do histórico do escoamento, da geometria e da distância às paredes e devem ser modeladas ou medidas. A viscosidade cinemática dissipa a energia das flutuações em calor, enquanto o cisalhamento médio a produz por meio de $\rho\overline{u'_i u'_j}\partial_j\bar u_i$.

## Dedução

Tome a equação de Navier-Stokes e separe cada variável primitiva em média mais flutuação. A média temporal de um termo linear é a média do termo médio porque $\overline{u'} = 0$. O termo produto $u_j\partial_j u_i$ se expande em $(\bar u_j + u'_j)\partial_j(\bar u_i + u'_i) = \bar u_j\partial_j\bar u_i + \bar u_j\partial_j u'_i + u'_j\partial_j\bar u_i + u'_j\partial_j u'_i$. A média elimina os dois termos cruzados lineares. Para o termo quadrático use $u'_j\partial_j u'_i = \partial_j(u'_j u'_i) - u'_i\partial_j u'_j$; a segunda parcela se anula pela continuidade das flutuações. Portanto, a média é $\partial_j\overline{u'_i u'_j}$. Movendo-a para o lado direito da equação de momento, obtém-se um termo do tipo tensão $-\rho\overline{u'_i u'_j}$ que aparece com um sinal positivo de divergente, como a tensão viscosa. Para uma única componente, $u_{\mathrm{rms}}^2 = \overline{u'^2}$, e se $\overline{u'v'} = R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}}$ com $|R_{uv}| \le 1$ pela desigualdade de Cauchy-Schwarz, a magnitude da tensão de cisalhamento segue. A energia cinética turbulenta é a soma das três tensões normais de Reynolds dividida por $2\rho$.

## Exemplo resolvido

Um escoamento de ar turbulento tem densidade $1,2\text{ kg/m}^3$, velocidade média $10\text{ m/s}$ e intensidade de turbulência $5,0\%$. Suas componentes rms são $0,50\text{ m/s}$, $0,30\text{ m/s}$ e $0,20\text{ m/s}$, com coeficiente de correlação $u'v'$ igual a 0,40. Encontre o rms da intensidade de turbulência de uma componente, a magnitude da tensão de cisalhamento de Reynolds e a energia cinética turbulenta por unidade de massa.
1. Flutuação de velocidade: $u_{\mathrm{rms}} = 10(5,0/100) = 0,50\text{ m/s}$.
2. Tensão de cisalhamento de Reynolds: $\rho R_{uv}u_{\mathrm{rms}}v_{\mathrm{rms}} = 1,2(0,40)(0,50)(0,30) = 0,072\text{ Pa}$.
3. Energia cinética turbulenta: $k = \frac{1}{2}(0,50^2 + 0,30^2 + 0,20^2) = 0,190\text{ m}^2/\text{s}^2$.
A taxa de dissipação em pequena escala que equilibra essa produção de energia é determinada pelos grandes vórtices e pela cascata de energia.

## Contraexemplo

Um estudante trata a intensidade de turbulência como a amplitude de pico de uma flutuação senoidal. Para uma flutuação $u' = 0,50\sin(\omega t)\text{ m/s}$, o rms é $0,50/\sqrt{2} = 0,354\text{ m/s}$, e não 0,50, de modo que usar a amplitude de pico superestima a intensidade em 41 por cento. Outro contraexemplo é supor que a tensão de cisalhamento de Reynolds é zero sempre que o gradiente de velocidade média é não nulo, mas o escoamento é laminar; modelos de turbulência não devem ser aplicados indiscriminadamente. Por outro lado, em turbulência isotrópica as tensões normais de Reynolds são iguais e todas as componentes de cisalhamento se anulam, mas a energia cinética turbulenta ainda é não nula; um estudante que iguala o tensor completo de tensões de Reynolds a zero quando $\overline{u'v'} = 0$ ignora completamente as tensões normais.

## Erro comum

Omitir a densidade em $\tau_{ij} = -\rho\overline{u'_i u'_j}$ fornece a tensão de Reynolds cinemática em m²/s² em vez de tensão em Pa. Calcular a média de um produto como o produto das médias, $\overline{u'v'} = \overline{u'}\overline{v'} = 0$, elimina erroneamente toda a tensão de Reynolds e todo o transporte turbulento de momento. Usar uma componente rms como a intensidade de turbulência total ou contar componentes duas vezes em $k$ distorce as estimativas de energia. Por fim, confundir o coeficiente de correlação $R_{uv}$ com a própria tensão de Reynolds ignora a normalização pelo rms.

## Conceitos relacionados

Esta aula se baseia nas equações de Navier-Stokes para fluidos newtonianos e em Covariância e correlação. Ela fornece a base para a modelagem de turbulência, a cascata de energia e o escalonamento da microescala de Kolmogorov.
