# Movimento browniano geométrico e retornos lognormais

O movimento browniano geométrico é o modelo contínuo padrão para o preço positivo de uma ação. O preço em si tem distribuição lognormal, enquanto os log-retornos são normais com média igual ao drift aritmético menos metade da taxa de variância vezes o tempo. Essa distinção entre drift aritmético, log-retorno esperado e preço esperado é essencial em toda a precificação de opções.

## Movimento browniano geométrico e retornos lognormais: definição e hipóteses

Seja $S_t>0$ seguindo a equação diferencial estocástica do movimento browniano geométrico
$$dS_t=\mu S_t\,dt+\sigma S_t\,dW_t,$$
em que $W_t$ é um movimento browniano padrão sob uma medida de probabilidade, $\mu\in\mathbb{R}$ é o drift aritmético e $\sigma>0$ é a volatilidade. Aplicando a fórmula de Itô a $\ln S_t$, obtém-se
$$d\ln S_t=\left(\mu-\frac{1}{2}\sigma^2\right)dt+\sigma\,dW_t,$$
de modo que, ao longo de um horizonte $t\ge 0$, o log-retorno é normal:
$$\ln\frac{S_t}{S_0}\sim\mathcal{N}\left(\left(\mu-\frac{1}{2}\sigma^2\right)t,\ \sigma^2 t\right).$$
Equivalentemente, $S_t=S_0\exp((\mu-\frac{1}{2}\sigma^2)t+\sigma W_t)$ é lognormal. Sua esperança é $E[S_t]=S_0e^{\mu t}$ e sua mediana é $S_0e^{(\mu-\frac{1}{2}\sigma^2)t}$. O modelo supõe drift e volatilidade constantes, negociação contínua, ausência de saltos, mercados sem fricções e uma única fonte de risco browniano. Em $t=0$ a fórmula retorna $S_0$; quando $\sigma=0$ ela se reduz ao crescimento exponencial determinístico $S_0e^{\mu t}$. Sob a medida neutra ao risco, o mesmo processo tem drift $r-q$ em vez de $\mu$.

## Movimento browniano geométrico e retornos lognormais: dedução e fórmulas centrais

A fórmula de Itô para uma função suave $f(S,t)$ fornece
$$df=\left(f_t+\mu S f_S+\frac{1}{2}\sigma^2 S^2 f_{SS}\right)dt+\sigma S f_S\,dW_t.$$
Aplique-a a $f(S,t)=\ln S$. Então $f_S=1/S$, $f_{SS}=-1/S^2$ e o coeficiente de difusão é $\sigma S(1/S)=\sigma$, enquanto o drift é $\mu S(1/S)+\frac{1}{2}\sigma^2 S^2(-1/S^2)=\mu-\frac{1}{2}\sigma^2$. Integrando de 0 a $t$, obtém-se $\ln S_t-\ln S_0=(\mu-\frac{1}{2}\sigma^2)t+\sigma W_t$, e exponenciando chega-se à solução em forma fechada. A esperança decorre da função geradora de momentos de uma variável aleatória normal: $E[e^{\sigma W_t}]=e^{\frac{1}{2}\sigma^2t}$, logo $E[S_t]=S_0e^{(\mu-\frac{1}{2}\sigma^2)t}e^{\frac{1}{2}\sigma^2t}=S_0e^{\mu t}$. A mediana é a exponencial do log-retorno médio porque a exponencial é monótona. Como $\ln$ é côncava, a desigualdade de Jensen fornece $E[\ln S_t]< \ln E[S_t]$ sempre que $\sigma>0$.

## Movimento browniano geométrico e retornos lognormais: exemplo resolvido e casos-limite

Suponha que uma ação seja negociada a $S_0=100$ dólares com drift aritmético $\mu=8$ por cento e volatilidade $\sigma=20$ por cento ao longo de $T=1$ ano. O preço esperado é
$$E[S_T]=100e^{0.08}=108{,}33\text{ dólares},$$
enquanto o preço mediano é
$$S_0e^{(\mu-\frac{1}{2}\sigma^2)T}=100e^{0.08-0.02}=106{,}18\text{ dólares}.$$
O log-retorno esperado em capitalização contínua, em porcentagem, é $(\mu-\frac{1}{2}\sigma^2)T\times 100=(0.08-0.02)\times 100=6{,}00$ por cento. O log-preço esperado é $\ln 100+0.06=4{,}67$, ao passo que $\ln E[S_T]=4{,}69$ é ligeiramente maior. No caso-limite $\sigma=0$, a mediana e o preço esperado são ambos iguais a $100e^{0.08}=108{,}33$ dólares, e o log-retorno médio é igual ao drift aritmético vezes $T$.

## Contraexemplo e armadilhas comuns

A afirmação de que o log-retorno esperado é igual ao drift aritmético $\mu$ é falsa quando a volatilidade é positiva. Com $\mu=8$ por cento e $\sigma=20$ por cento ao longo de um ano, o log-retorno esperado é $8-2=6$ por cento, e não 8 por cento. Equivalentemente, o preço mediano 106,18 dólares está abaixo do preço esperado 108,33 dólares, e $E[\ln S_T]=4{,}67$ está abaixo de $\ln E[S_T]=4{,}69$. O exemplo satisfaz volatilidade positiva e parâmetros constantes, e ilustra a correção de Itô $-\frac{1}{2}\sigma^2$ em vez de uma violação do modelo.

### Erro comum

Um erro comum é modelar o retorno aritmético como normal ou esquecer o termo $-\frac{1}{2}\sigma^2$ na média do log-retorno, o que superestima os preços medianos e log-esperados. Outro erro é usar o preço esperado $S_0e^{\mu T}$ como mediana ou como log-preço esperado. Ao passar para a precificação neutra ao risco, o drift também deve mudar de $\mu$ para $r-q$; manter o drift físico em uma esperança de precificação produz um preço que reflete o retorno esperado do ativo em vez da ausência de arbitragem.

## Conceitos relacionados

Esta aula se apoia no movimento browniano e na fórmula de Itô e fornece o processo estocástico por trás da EDP de Black-Scholes-Merton. Ela leva diretamente às mudanças de drift de Girsanov na medida neutra ao risco, à distribuição lognormal do valor terminal usada em preços de opções em forma fechada, às esperanças de Feynman-Kac e à simulação de Monte Carlo de trajetórias de ativos.
