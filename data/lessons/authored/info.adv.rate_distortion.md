# Compressão com perdas e a função taxa-distorção

A compressão com perdas permite uma quantidade controlada de distorção em troca de uma taxa menor. A função taxa-distorção fornece a informação mútua mínima necessária para representar uma fonte com distorção não superior a um nível prescrito.

## Definição da função taxa-distorção

Seja $X$ uma fonte com distribuição $p(x)$ sobre um alfabeto finito ou contínuo e seja $d(x,\hat x)\ge0$ uma medida de distorção por símbolo. Para $D\ge0$, a função taxa-distorção em bits por símbolo da fonte é
$$R(D)=\min_{p(\hat x\mid x):\ \mathbb E[d(X,\hat X)]\le D} I(X;\hat X),$$
em que a lei conjunta deve ter marginal $p(x)$ e a esperança é calculada sobre $p(x)p(\hat x\mid x)$. A função é não crescente e convexa em $D$, satisfaz $R(D)=0$ para $D\ge D_{\max}=\min_{\hat x}\mathbb E[d(X,\hat x)]$ e é o ínfimo das taxas para as quais existem códigos de bloco com distorção média no máximo $D$.

## Fonte binária sob distorção de Hamming

Para uma fonte Bernoulli$(p)$ com distorção de Hamming $d(x,\hat x)=\mathbf 1\{x\ne\hat x\}$, a função taxa-distorção é
$$R(D)=h_2(p)-h_2(D),\qquad 0\le D\le\min(p,1-p),$$
e $R(D)=0$ para $D\ge\min(p,1-p)$. Para uma fonte binária equilibrada $p=1/2$, isso se simplifica para $R(D)=1-h_2(D)$ para $0\le D\le 1/2$. A atingibilidade usa cobertura aleatória de sequências típicas por $2^{nR}$ palavras-código de reprodução cujas bolas de Hamming de raio $D$ cobrem o conjunto típico. A recíproca aplica a desigualdade de Fano à reconstrução.

## Fonte gaussiana sob distorção de erro quadrático

Para uma fonte gaussiana com variância $\sigma^2$ e distorção de erro quadrático $d(x,\hat x)=(x-\hat x)^2$, a função taxa-distorção é
$$R(D)=\frac12\log_2\frac{\sigma^2}{D},\qquad 0<D\le\sigma^2,$$
e $R(D)=0$ para $D\ge\sigma^2$. Invertendo, obtém-se a distorção mínima à taxa $R$:
$$D(R)=\sigma^2\,2^{-2R}.$$
O canal de teste que atinge o limite é $\hat X=X+Z$ com ruído reverso gaussiano, e a recíproca decorre do limite de entropia máxima $h(X-\hat X)\le\tfrac12\log_2(2\pi e D)$ juntamente com as identidades de processamento de dados e de entropia condicional.

## Dedução

Para uma fonte Bernoulli$(p)$ sob distorção de Hamming, um canal de teste binário simétrico com probabilidade de cruzamento $D$ fornece $I(X;\hat X)=H(X)-H(X\mid\hat X)=h_2(p)-h_2(D)$ para $0\le D\le\min(p,1-p)$, e a desigualdade de Fano sobre a reconstrução fornece a recíproca correspondente. Para uma fonte gaussiana com variância $\sigma^2$ e erro quadrático, o canal de teste gaussiano reverso $X=\hat X+Z$ com $Z\sim N(0,D)$ fornece
$$I(X;\hat X)=h(X)-h(Z)=\tfrac12\log_2\frac{\sigma^2}{D},$$
enquanto $h(X-\hat X)\le\tfrac12\log_2(2\pi e D)$ limita a recíproca por baixo.

## Exemplo resolvido

Considere uma fonte Bernoulli com $p=1/4$ e distorção de Hamming $D=1/8$. Como $1/8\le\min(1/4,3/4)$, a fórmula taxa-distorção se aplica:
$$R(1/8)=h_2(1/4)-h_2(1/8)=0,811278-0,543564=0,267714\text{ bits por símbolo}.$$
Para uma fonte gaussiana com variância $\sigma^2=16$ e distorção de erro quadrático $D=1$, a taxa é
$$R(1)=\tfrac12\log_2\frac{16}{1}=\tfrac12\cdot 4=2\text{ bits por símbolo}.$$
Aplicando a fórmula gaussiana de trás para frente com taxa $R=2$, obtém-se a distorção $D=16\cdot 2^{-4}=1$, consistente com o valor obtido diretamente.

## Contraexemplo

A fórmula binária deve ser truncada em zero além de $D_{\max}$. Para uma fonte Bernoulli com $p=0,1$, a expressão $h_2(0,1)-h_2(0,5)=0,469 -1=-0,531$ bits é negativa quando $D=1/2$. O valor verdadeiro é $R(1/2)=0$, pois o limiar de distorção é $D_{\max}=\min(p,1-p)=0,1$, e qualquer distorção acima de 0,1 pode ser atingida com uma reconstrução constante à taxa zero. Taxas negativas são impossíveis pela definição como informação mútua.

### Erro comum

Um erro comum é calcular a fórmula binária de taxa-distorção fora de seu domínio $0\le D\le\min(p,1-p)$, ou usar a fórmula gaussiana de erro quadrático com distorção de Hamming. Outro erro é confundir a variável de distorção $D$ com uma inclinação de taxa-distorção ou esquecer que $R(D)$ é convexa e decrescente, com tangente vertical em $D=0$ para a fonte binária equilibrada.

## Conceitos relacionados

Esta aula se baseia em codificação de fonte e informação mútua e conduz às curvas binária e gaussiana de taxa-distorção, à quantização e à codificação conjunta de fonte e canal.
