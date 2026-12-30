# Tensão superficial e salto de Young-Laplace

Em uma interface líquido-gás ou líquido-líquido, as moléculas experimentam forças atrativas desiguais dos dois lados, criando uma tensão superficial que resiste ao aumento da área interfacial. Uma interface curva suporta um salto de pressão entre os dois lados, com magnitude determinada pela tensão superficial e pelas curvaturas principais por meio da equação de Young-Laplace. A tensão superficial também impulsiona a ascensão capilar em tubos estreitos e determina a pressão em excesso de gotas e bolhas.

## Salto de pressão de Young-Laplace em uma interface esférica

Para uma interface esférica de raio $R$ com tensão superficial $\gamma$, a equação de Young-Laplace fornece o salto de pressão
$$\Delta p = p_{\mathrm{interna}} - p_{\mathrm{externa}} = \frac{2\gamma}{R}.$$
A pressão é maior no lado côncavo, que para uma gota é o interior. Com $\gamma = 70\text{ mN/m}$ e $R = 1,0\text{ mm}$, $\Delta p = 2(0,070)/(0,001) = 140\text{ Pa}$. Gotas menores suportam saltos de pressão maiores; dobrar o raio reduz o salto pela metade. A tensão superficial tem unidades de N/m, equivalentes a energia por área J/m².

## Ascensão capilar em um tubo circular

Quando um líquido que molha a superfície sobe em um tubo de raio $r$, a força vertical da tensão superficial ao longo da linha de contato é $2\pi r\gamma\cos\theta$, onde $\theta$ é o ângulo de contato. Ela equilibra o peso da coluna de líquido $\pi r^2 h\rho g$, resultando em
$$h = \frac{2\gamma\cos\theta}{\rho g r}.$$
Para água com $\gamma = 70\text{ mN/m}$, $\theta = 0^\circ$, $\rho = 1000\text{ kg/m}^3$ e $r = 0,5\text{ mm}$, $h = 2(0,070)(1)/(1000(9,81)(0,0005)) = 0,0285\text{ m} = 28,5\text{ mm}$. Tubos mais estreitos elevam o líquido mais alto; um ângulo de contato não molhante acima de $90^\circ$ produz depressão capilar.

## Pressão em excesso de uma bolha de sabão

Uma bolha de sabão tem duas interfaces, uma superfície interna e uma externa, de modo que o salto de pressão total através do filme é o dobro do de uma única gota:
$$\Delta p = \frac{4\gamma}{R}.$$
Para uma bolha de sabão de raio $R = 2,0\text{ mm}$ com tensão superficial $30\text{ mN/m}$, $\Delta p = 4(0,030)/(0,002) = 60\text{ Pa}$. A fórmula trata o filme como tendo a mesma tensão superficial em ambas as faces e despreza a pequena espessura do filme. Se a bolha estiver conectada à atmosfera por uma válvula, o ar escoa para fora até que a pressão interna iguale a ambiente mais o salto necessário.

## Definições e equações governantes

Seja $\Sigma$ uma interface suave separando dois fluidos com tensão superficial $\gamma$ (energia por unidade de área ou força por unidade de comprimento). O balanço mecânico de tração através da interface fornece a equação de Young-Laplace $\Delta p = \gamma(1/R_1 + 1/R_2)$, onde $R_1$ e $R_2$ são os raios principais de curvatura com sinais escolhidos de modo que uma interface convexa envolvendo o lado de maior pressão tenha curvatura positiva. Para uma esfera, ambos os raios são iguais a $R$, resultando em $\Delta p = 2\gamma/R$; para uma interface cilíndrica, um raio é infinito e $\Delta p = \gamma/R$. Para um filme de sabão com duas superfícies, o salto dobra para $4\gamma/R$. Em um tubo capilar vertical de raio $r$, a linha de contato tem comprimento $2\pi r$ e a componente vertical da força de tensão superficial é $2\pi r\gamma\cos\theta$. O equilíbrio estático de forças verticais iguala isso ao peso da coluna elevada $\rho g\pi r^2 h$, desprezando o volume do menisco e a pequena densidade do ar.

## Dedução

Considere uma gota esférica cortada ao meio por um plano que passa pelo seu centro. A força resultante de pressão que empurra os dois hemisférios um contra o outro é $\Delta p$ vezes a área circular projetada $\pi R^2$, porque a pressão sobre a calota esférica integra-se à mesma força que sobre sua projeção equatorial. A tensão superficial ao longo do equador puxa as duas metades uma contra a outra com força $\gamma$ por unidade de comprimento vezes a circunferência $2\pi R$, resultando em $\Delta p\,\pi R^2 = 2\pi R\gamma$ e, portanto, $\Delta p = 2\gamma/R$. Para uma superfície curva geral, o mesmo balanço de forças sobre um pequeno elemento fornece $\Delta p = \gamma(1/R_1 + 1/R_2)$ a partir das duas curvaturas principais. Para uma bolha de sabão, corte-a através do filme: o corte expõe duas superfícies, cada uma de comprimento $2\pi R$, de modo que a força de tensão superficial é $4\pi R\gamma$ e $\Delta p\,\pi R^2 = 4\pi R\gamma$ resulta em $4\gamma/R$. Para a ascensão capilar, equilibre a força vertical de tensão superficial $2\pi r\gamma\cos\theta$ contra o peso da coluna $\pi r^2 h\rho g$; resolvendo, obtém-se a fórmula da ascensão.

## Exemplo resolvido

Uma gota de água tem $\gamma = 70\text{ mN/m}$ e raio $1,0\text{ mm}$. Encontre sua diferença de pressão interna menos externa. Uma bolha de sabão tem $\gamma = 30\text{ mN/m}$ e raio $2,0\text{ mm}$; encontre sua pressão em excesso. Encontre também a ascensão capilar para água em um tubo de raio $0,5\text{ mm}$ com ângulo de contato $0^\circ$.
1. Gota: $\Delta p = 2\gamma/R = 2(0,070)/(0,001) = 140\text{ Pa}$.
2. Bolha de sabão: $\Delta p = 4\gamma/R = 4(0,030)/(0,002) = 60\text{ Pa}$.
3. Ascensão capilar: $h = 2\gamma\cos\theta/(\rho g r) = 2(0,070)(1)/((1000)(9,81)(0,0005)) = 0,0285\text{ m} = 28,5\text{ mm}$.
O valor da bolha usa o fator quatro de duas superfícies; usar dois gama/R para uma bolha de sabão subestimaria sua pressão por um fator de dois.

## Contraexemplo

Um estudante aplica a fórmula da gota $2\gamma/R$ a uma bolha de sabão e obtém metade do salto de pressão correto. Um filme de sabão tem duas interfaces, então um corte virtual através da bolha expõe duas linhas de tensão e o salto é $4\gamma/R$. Outro contraexemplo é um líquido com ângulo de contato $120^\circ$ em um tubo capilar: o cosseno é negativo e o líquido é deprimido em vez de elevado, de modo que a fórmula da ascensão fornece uma altura negativa e é necessária uma interpretação de sinal.

## Erro comum

Misturar o fator dois de interface única com o fator quatro da bolha de sabão é o erro mais frequente. Outro erro é usar o diâmetro do tubo em vez do raio na fórmula capilar, o que reduz pela metade a ascensão prevista. Esquecer de converter a tensão superficial de mN/m para N/m causa um erro de fator mil na pressão e na altura. Por fim, assumir um ângulo de contato de zero só é justificado para um líquido que molha perfeitamente uma superfície limpa.

## Conceitos relacionados

Esta aula baseia-se em Equilíbrio hidrostático e empuxo e Curvatura de curvas e superfícies. Ela fornece a base para a ruptura de gotas, molhamento, escoamento impulsionado por capilaridade e mecânica dos fluidos multifásicos.
