# Cascata de energia e escala de Kolmogorov

A energia cinética turbulenta é produzida pelo cisalhamento médio em grandes escalas e transferida por uma cascata de estiramento de vórtices em direção a escalas menores, onde a viscosidade a dissipa em energia interna. As hipóteses de similaridade de Kolmogorov de 1941 afirmam que, para números de Reynolds suficientemente altos, as estatísticas de pequena escala dependem apenas da viscosidade cinemática e da taxa média de dissipação. A análise dimensional então fixa as escalas de comprimento, tempo e velocidade de dissipação e prevê o espectro de energia na faixa inercial. Essas leis de escala explicam por que a turbulência abrange uma ampla faixa de escalas e por que resolver cada vórtice em simulação direta é caro.

## Escalas de dissipação de Kolmogorov

As hipóteses de Kolmogorov implicam que as menores escalas dissipativas dependem apenas da viscosidade cinemática $\nu$ (m²/s) e da taxa de dissipação $\varepsilon$ (m²/s³). A análise dimensional fornece as escalas de comprimento, tempo e velocidade de Kolmogorov
$$\eta = \left(\frac{\nu^3}{\varepsilon}\right)^{1/4},\qquad \tau_\eta = \left(\frac{\nu}{\varepsilon}\right)^{1/2},\qquad u_\eta = (\nu\varepsilon)^{1/4}.$$
Para o ar com $\nu = 15\text{ mm}^2/\text{s} = 15\times10^{-6}\text{ m}^2/\text{s}$ e $\varepsilon = 0,10\text{ m}^2/\text{s}^3$, $\eta = [(15\times10^{-6})^3/0,10]^{1/4} = 0,4286\text{ mm}$. O número de Reynolds das escalas de dissipação, $u_\eta\eta/\nu$, é da ordem de um por construção, e é por isso que os efeitos viscosos e inerciais se equilibram ali.

## Espectro de energia de Kolmogorov na faixa inercial

Entre as grandes escalas que contêm energia e a escala dissipativa de Kolmogorov encontra-se uma subfaixa inercial na qual a energia se transfere através dos vórtices sem produção ou dissipação significativas. A análise dimensional de Kolmogorov fornece o espectro de energia
$$E(k) = C_K\,\varepsilon^{2/3}k^{-5/3},$$
com $C_K \approx 1,5$ para turbulência tridimensional. Com $\varepsilon = 0,10\text{ m}^2/\text{ s}^3$ e número de onda $k = 10\text{ m}^{-1}$, $E(k) = 1,5(0,10)^{2/3}(10)^{-5/3} = 0,00696\text{ m}^3/\text{ s}^2$. A lei de potência de cinco terços é a assinatura da cascata direta de energia; um gráfico log-log de $E(k)$ em função de $k$ tem inclinação $-5/3$ na faixa inercial. O espectro deve ser truncado na faixa de dissipação em $k \sim 1/\eta$, onde a viscosidade remove energia rapidamente.

## Escalas de velocidade e tempo de Kolmogorov

A velocidade e o tempo de pequena escala decorrem diretamente do mesmo balanço dimensional. Com as mesmas propriedades do ar $\nu = 15\text{ mm}^2/\text{s}$ e $\varepsilon = 0,10\text{ m}^2/\text{s}^3$, a escala de velocidade é
$$u_\eta = (\nu\varepsilon)^{1/4} = [(15\times10^{-6})(0,10)]^{1/4} = 0,0350\text{ m/s} = 35,00\text{ mm/s},$$
e a escala de tempo é $\tau_\eta = (\nu/\varepsilon)^{1/2} = (1,5\times10^{-4})^{1/2} = 0,0122\text{ s}$. Os menores vórtices giram muito rapidamente e contêm energia ínfima, pois a maior parte da energia cinética turbulenta reside nas grandes escalas. A razão entre o comprimento do grande vórtice $L$ e $\eta$ cresce como $Re_L^{3/4}$, de modo que, em números de Reynolds altos, a simulação numérica direta precisa resolver uma faixa enorme de escalas.

## Definições e equações governantes

O escoamento turbulento em número de Reynolds alto contém vórtices em uma ampla faixa de escalas. A energia cinética entra na grande escala integral $L$, onde o cisalhamento médio gera flutuações de velocidade da ordem de $u_L = k^{1/2}$. Na cascata de energia, o estiramento não linear de vórtices transfere energia das grandes para as pequenas escalas com um fluxo $\varepsilon$ (energia por massa por tempo) aproximadamente constante ao longo da faixa inercial, pois a dissipação é desprezível nas grandes escalas e a produção é desprezível nas pequenas escalas. Em turbulência homogênea estatisticamente estacionária, a taxa média de dissipação é igual à taxa de produção determinada pelas grandes escalas, $\varepsilon \sim u_L^3/L$. Nas menores escalas, a viscosidade $\nu$ deve entrar para dissipar energia. A primeira hipótese de similaridade de Kolmogorov afirma que, para números de Reynolds suficientemente altos, as estatísticas de pequena escala são unicamente determinadas por $\nu$ e $\varepsilon$ e são universais. A análise dimensional então fixa as únicas combinações de comprimento, tempo e velocidade construídas a partir dessas duas grandezas: $\eta = (\nu^3/\varepsilon)^{1/4}$, $\tau_\eta = (\nu/\varepsilon)^{1/2}$ e $u_\eta = (\nu\varepsilon)^{1/4}$. O número de Reynolds correspondente é $u_\eta\eta/\nu = 1$. A segunda hipótese afirma que, na subfaixa inercial $\eta \ll 1/k \ll L$, o espectro de energia depende apenas de $\varepsilon$ e $k$; a única combinação dimensionalmente consistente é $E(k) \propto \varepsilon^{2/3}k^{-5/3}$, com uma constante universal de Kolmogorov $C_K$. O comprimento de dissipação em relação à escala integral satisfaz $L/\eta \sim Re_L^{3/4}$, usando $\varepsilon \sim u_L^3/L$ e $Re_L = u_L L/\nu$. O tempo de pequena escala $\tau_\eta = \sqrt{\nu/\varepsilon}$ decorre do equilíbrio entre o tempo de difusão viscosa $\eta^2/\nu$ e o tempo de rotação do vórtice $\eta/u_\eta$.

## Dedução

Mostre cada escala por análise dimensional em unidades de massa-comprimento-tempo. A viscosidade tem dimensão $L^2/T$ e a dissipação $\varepsilon$ tem $L^2/T^3$. Busque comprimento $\eta \propto \nu^a\varepsilon^b$. As dimensões de comprimento dão $2a+2b = 1$ e as dimensões de tempo dão $-a-3b = 0$. Resolvendo, obtém-se $a=3/4, b=-1/4$, logo $\eta = (\nu^3/\varepsilon)^{1/4}$. Para o tempo $\tau \propto \nu^c\varepsilon^d$: comprimento $2c+2d=0$ e tempo $-c-3d=1$, o que dá $c=1/2, d=-1/2$, logo $\tau_\eta = (\nu/\varepsilon)^{1/2}$. Para a velocidade $u = \eta/\tau = (\nu\varepsilon)^{1/4}$. O espectro de energia tem dimensão de energia por massa por número de onda: $L^3/T^2$. Com $\varepsilon$ de dimensão $L^2/T^3$ e $k$ de dimensão $1/L$, o produto $\varepsilon^{2/3}k^{-5/3}$ tem dimensões $(L^{4/3}/T^2)(L^{5/3}) = L^3/T^2$, coincidindo com o espectro. Na faixa inercial, as únicas grandezas disponíveis são $\varepsilon$ e $k$, pois nem o forçamento de grande escala nem a viscosidade afetam a transferência de energia ali; a constante de proporcionalidade $C_K$ é fixada por experimento e fenomenologia em cerca de 1,5. A identidade da taxa de cascata $\varepsilon \sim u_L^3/L$ implica $L/\eta \sim (u_L L/\nu)^{3/4} = Re_L^{3/4}$.

## Exemplo resolvido

O ar turbulento tem $\nu = 15\text{ mm}^2/\text{ s}$ e taxa de dissipação $\varepsilon = 0,10\text{ m}^2/\text{ s}^3$. Encontre a escala de comprimento de Kolmogorov, a escala de velocidade e o espectro de energia em $k = 10\text{ m}^{-1}$.
1. Comprimento de Kolmogorov: $\eta = ((15\times10^{-6})^3/0,10)^{1/4} = 0,4286\text{ mm}$.
2. Velocidade de Kolmogorov: $u_\eta = ((15\times10^{-6})(0,10))^{1/4} = 0,0350\text{ m/s} = 35,00\text{ mm/s}$.
3. Escala de tempo: $\tau_\eta = ((15\times10^{-6})/0,10)^{1/2} = 0,0122\text{ s}$.
4. Espectro: $E(10) = 1,5(0,10)^{2/3}(10)^{-5/3} = 0,00696\text{ m}^3/\text{ s}^2$.
A escala de comprimento é submilimétrica, enquanto a escala de tempo é de milissegundos, mostrando quão pequenos e rápidos são os vórtices dissipativos em comparação com um escoamento em escala de laboratório.

## Contraexemplo

Um estudante usa o espectro de cinco terços de Kolmogorov para prever o espectro de energia em números de onda comparáveis ao número de onda de dissipação $1/\eta$ e espera a mesma lei de potência até $k \to \infty$. Na realidade, o espectro se curva para baixo e cai exponencialmente na faixa de dissipação, porque a viscosidade drena energia desses modos; a lei de potência da faixa inercial se aplica apenas entre $1/L$ e $1/\eta$. Outro contraexemplo é aplicar a escala de Kolmogorov homogênea e isotrópica a um escoamento limitado por parede muito próximo a ela, onde a anisotropia, a produção por cisalhamento médio e o bloqueio da parede dominam e as hipóteses de equilíbrio local falham. As hipóteses de escala exigem número de Reynolds alto e separação de escalas $\eta \ll L$.

## Erro comum

Omitir a raiz quarta ou elevar ao cubo a grandeza errada em $\eta = (\nu^3/\varepsilon)^{1/4}$ desloca a escala de dissipação por fatores grandes. Misturar viscosidade cinemática em mm²/s com taxa de dissipação em m²/s³ sem converter para unidades consistentes altera $\eta$ por um fator de $10^{3/4}$. Ler a inclinação do espectro como $-3/2$ ou $-4/3$ em vez de $-5/3$ identifica incorretamente a escala da faixa inercial. Por fim, supor que $\eta$ depende da velocidade do grande vórtice independentemente da viscosidade contradiz a primeira hipótese de similaridade de Kolmogorov; uma vez dados $\nu$ e $\varepsilon$, $\eta$ fica determinado.

## Conceitos relacionados

Esta aula se baseia na decomposição de Reynolds e na tensão de Reynolds e na análise dimensional e no teorema Pi de Buckingham. Ela fornece a base para a modelagem de turbulência, a simulação de grandes vórtices e a escala do custo computacional com o número de Reynolds.
