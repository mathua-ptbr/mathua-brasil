# Utilidade esperada e aversão ao risco de Arrow-Pratt

A utilidade esperada ordena pagamentos incertos ponderando a utilidade de cada resultado pela sua probabilidade. A concavidade da função de utilidade captura a aversão ao risco, e os coeficientes de Arrow-Pratt medem quão fortemente um dólar marginal de risco é indesejado em um dado nível de riqueza.

## Utilidade esperada e aversão ao risco: definição e hipóteses

Seja $U$ uma função de utilidade sobre a riqueza $w$ em um intervalo da reta real positiva, duas vezes diferenciável com $U'(w)>0$. Para uma riqueza aleatória $W$ com probabilidades $p_i$, a utilidade esperada é
$$E[U(W)]=\sum_i p_i U(w_i).$$
Aversão ao risco significa $U''(w)<0$, de modo que $U$ é estritamente côncava. O coeficiente de aversão absoluta ao risco de Arrow-Pratt é
$$A(w)=-\frac{U''(w)}{U'(w)},$$
e a aversão relativa ao risco é $R(w)=wA(w)$. Para a utilidade com aversão relativa ao risco constante (CRRA)
$$U(w)=\frac{w^{1-\gamma}}{1-\gamma},\qquad \gamma>0,\ \gamma\ne 1,$$
com $U(w)=\ln w$ em $\gamma=1$, obtém-se $A(w)=\gamma/w$ e $R(w)=\gamma$. Para a utilidade exponencial $U(w)=-e^{-aw}$ com $a>0$, $A(w)=a$ é constante. Para um pequeno jogo de média zero $X$ com variância $\sigma^2$, o prêmio de risco de segunda ordem é $\pi\approx\frac{1}{2}A(w)\sigma^2$. A dedução usa uma representação de utilidade esperada de von Neumann-Morgenstern e riqueza positiva suave; ela não se aplica diretamente se a riqueza puder se tornar negativa sob utilidade potência.

## Utilidade esperada e aversão ao risco: dedução e fórmulas centrais

Tome uma expansão de Taylor de $U$ em torno da riqueza atual $w$ para um pequeno jogo $X$ com $E[X]=0$ e $\operatorname{Var}(X)=\sigma^2$:
$$E[U(w+X)]\approx U(w)+\frac{1}{2}U''(w)\sigma^2.$$
O equivalente certo $w-\pi$ satisfaz $U(w-\pi)\approx U(w)-\pi U'(w)$. Igualando as duas expressões e resolvendo, obtém-se
$$\pi\approx-\frac{U''(w)}{2U'(w)}\sigma^2=\frac{1}{2}A(w)\sigma^2.$$
Para a utilidade CRRA, derive $U'(w)=w^{-\gamma}$ para obter $U''(w)=-\gamma w^{-\gamma-1}$, de modo que $A(w)=\gamma/w$ e $R(w)=w(\gamma/w)=\gamma$. Para a utilidade logarítmica $\gamma=1$, a utilidade esperada é $E[\ln W]$ e sua inversa mapeia a utilidade esperada de volta para um equivalente certo dado pela média geométrica. O coeficiente de aversão relativa ao risco é invariante à escala porque multiplicar a riqueza e o tamanho do jogo por uma constante deixa $R$ inalterado.

## Utilidade esperada e aversão ao risco: exemplo resolvido e casos-limite

Suponha que um investidor com utilidade logarítmica enfrente um jogo justo que paga 150 dólares ou 50 dólares com probabilidades iguais. A utilidade esperada é
$$E[\ln W]=0,5\ln 150+0,5\ln 50=\ln\sqrt{7500}\approx 4,46.$$
O equivalente certo é $\sqrt{150\times 50}=86,60$ dólares, enquanto o valor esperado é 100 dólares, de modo que o prêmio de risco é $100-86,60=13,40$ dólares. Para um investidor CRRA com $\gamma=2$ e riqueza de 100 dólares, a aversão absoluta ao risco é $A=2/100=0,02$. Um pequeno jogo com desvio padrão de 10 dólares tem, portanto, prêmio de risco $\pi\approx 0,5\times 0,02\times 100=1,00$ dólar, enquanto dobrar o desvio padrão para 20 dólares eleva o prêmio aproximado para 4,00 dólares.

## Contraexemplo e armadilhas comuns

A afirmação de que o prêmio de risco escala linearmente com o desvio padrão é falsa na aproximação de Arrow-Pratt. Para o mesmo investidor CRRA com $A=0,02$, um jogo com desvio padrão de 10 dólares tem prêmio aproximado de 1,00 dólar, enquanto um jogo com desvio padrão de 20 dólares tem prêmio aproximado de 4,00 dólares em vez de 2,00 dólares, porque $\pi\approx\frac{1}{2}A\sigma^2$ é quadrático na volatilidade. A aproximação satisfaz todas as hipóteses de utilidade suave e mostra por que dobrar o risco quadruplica a compensação de segunda ordem.

### Erro comum

Um erro comum é confundir aversão absoluta e relativa ao risco. Para a utilidade CRRA, a aversão relativa ao risco é igual à constante $\gamma$, enquanto a aversão absoluta ao risco é $\gamma/w$ e diminui à medida que a riqueza aumenta. Outro erro é usar a riqueza esperada em vez da utilidade esperada para ordenar jogos, o que ignora a aversão ao risco, ou aplicar a aproximação para pequenos jogos a jogos grandes com resultados negativos, nos quais a expansão de Taylor é imprecisa e a utilidade potência pode não estar definida.

## Conceitos relacionados

Esta aula se baseia em esperança de probabilidade e cálculo diferencial. Ela leva a equivalentes certos, utilidade média-variância como aproximação quadrática, o critério de Kelly para utilidade logarítmica e cálculos de prêmio de risco na escolha de carteiras.
