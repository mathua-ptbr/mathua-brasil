# Curvas de taxa-distorção binária e gaussiana

Duas curvas de taxa-distorção reaparecem ao longo da compressão com perdas: a fonte binária equilibrada sob distorção de Hamming e a fonte gaussiana sob distorção de erro quadrático. Elas têm geometrias de distorção diferentes e domínios diferentes, mas compartilham a mesma forma convexa decrescente e uma relação exponencial entre taxa e distorção no caso gaussiano.

## Curva de taxa-distorção binária

Para uma fonte binária equilibrada sob distorção de Hamming $D\in[0,1/2]$, a curva é
$$R_{\mathrm{bin}}(D)=1-h_2(D),\qquad D(R)=\frac12\bigl(1-\sqrt{1-2^{1-2R}}\bigr)$$
para $0\le R\le1$. Em $D=0$ a taxa é 1 bit por símbolo, em $D=1/4$ a taxa é $1-h_2(1/4)=0,188722$ bits e em $D=1/2$ a taxa é zero. Para uma fonte enviesada com $p\ne1/2$, a fórmula passa a $R(D)=h_2(p)-h_2(D)$ em $0\le D\le\min(p,1-p)$, de modo que a taxa máxima com distorção zero é $h_2(p)$ em vez de um bit.

## Curva de taxa-distorção gaussiana

Para uma fonte gaussiana com variância $\sigma^2$ e distorção de erro quadrático, a curva é
$$R_{\mathrm{G}}(D)=\frac12\log_2\frac{\sigma^2}{D},\qquad D\in(0,\sigma^2],$$
com inversa $D(R)=\sigma^2 2^{-2R}$. Cada bit extra de taxa reduz o erro quadrático permitido por um fator de quatro, ou cerca de 6,02 dB de razão distorção-sinal. Com variância 16, a taxa com distorção $D=1$ é 2 bits por símbolo, enquanto com taxa $R=1$ a distorção é $16\cdot 2^{-2}=4$.

## Comparando curvas e projetando quantizadores

Ambas as curvas satisfazem o mesmo significado operacional, mas suas medidas de distorção diferem. A distorção de Hamming binária conta um erro de símbolo e seu limiar de taxa zero é $1/2$ para a fonte equilibrada; a distorção de erro quadrático é contínua e seu limiar de taxa zero é a variância $\sigma^2$. Nenhuma das fórmulas estima a outra. Um quantizador projetado para um alfabeto binário limitado deve ser avaliado com distorção de Hamming, enquanto uma fonte gaussiana contínua sob erro quadrático médio usa a curva gaussiana logarítmica. A teoria de quantização de alta taxa aproxima qualquer fonte suave por $R\approx h(X)-\tfrac12\log_2(12D)$ sob erro quadrático, o que difere da taxa gaussiana pela constante de lacuna de entropia.

## Dedução

Para uma fonte binária equilibrada $H(X)=1$ e a desigualdade de Fano limita $H(X\mid\hat X)\le h_2(D)$ quando a distorção de Hamming é $D$, logo $R(D)\ge 1-h_2(D)$; o canal de teste binário simétrico com probabilidade de cruzamento $D$ atinge a igualdade. Invertendo $R=1-h_2(D)$ obtém-se $D(R)=\tfrac12(1-\sqrt{1-2^{1-2R}})$. Para uma fonte gaussiana, o canal de teste $X=\hat X+Z$ com variância de erro $D$ dá $R(D)=h(X)-\tfrac12\log_2(2\pi e D)=\tfrac12\log_2(\sigma^2/D)$, cuja inversa é $D(R)=\sigma^2 2^{-2R}$.

## Exemplo resolvido

Tome a fonte binária equilibrada com distorção de Hamming $D=1/8$. A entropia binária é $h_2(1/8)=0,543564$ bits, logo
$$R_{\mathrm{bin}}(1/8)=1-0,543564=0,456436\text{ bits por símbolo}.$$
Para uma fonte gaussiana de variância 8 com distorção de erro quadrático $D=1$, a taxa é
$$R_{\mathrm{G}}(1)=\tfrac12\log_2 8=\tfrac12\cdot 3=1,5\text{ bits por símbolo}.$$
Inversamente, com taxa $R=1,5$ bits por símbolo, a distorção gaussiana é $D=8\cdot 2^{-3}=1$, coincidindo com o cálculo direto. Em $D=1/4$, a fonte binária equilibrada exige $1-h_2(1/4)=0,188722$ bits, mostrando que a distorção binária próxima de seu limiar é barata em taxa.

## Contraexemplo

Aplicar a fórmula da entropia gaussiana a uma fonte binária produz números inconsistentes. Uma variável binária equilibrada com probabilidade de erro $D=1/8$ sob distorção de Hamming tem taxa verdadeira 0,456436 bits, mas se substituirmos variância $1/4$ e distorção $1/8$ na fórmula gaussiana, obtemos $\tfrac12\log_2((1/4)/(1/8))=\tfrac12\log_2 2=0,5$ bits. As medidas de distorção e as geometrias das fontes são diferentes, então a discrepância não é um erro de arredondamento.

### Erro comum

Um erro comum é tratar as duas curvas como fórmulas intercambiáveis para o mesmo problema, ou substituir uma distorção de Hamming no logaritmo gaussiano e vice-versa. Outro erro é esquecer que a curva binária equilibrada termina na distorção $1/2$, enquanto a curva gaussiana se estende até a variância da fonte, e que fontes binárias enviesadas têm taxa máxima menor $h_2(p)$.

## Conceitos relacionados

Esta aula se baseia na função de taxa-distorção e na quantização e leva a codecs práticos com perdas, separação fonte-canal com distorção e alocação de taxa.
