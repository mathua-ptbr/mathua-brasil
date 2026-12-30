# Teorema de Girsanov e mudança de numéraire

O teorema de Girsanov muda a medida de probabilidade de um movimento browniano ao adicionar um desvio ao processo gerador, preservando a precificação sem arbitragem. Em finanças, a mudança da medida física para a medida neutra ao risco remove o preço de mercado do risco de todo ativo negociado, e a mudança de numéraire generaliza a mesma ideia para medidas a termo e de moeda estrangeira.

## Teorema de Girsanov e mudança de numéraire: definição e hipóteses

Seja $W_t$ um movimento browniano sob uma medida de probabilidade $\mathbb{P}$ e seja $\lambda_t$ um processo adaptado que satisfaz as condições de integrabilidade do teorema de Girsanov, como a condição de Novikov. Defina a densidade de Radon-Nikodym
$$\zeta_T=\exp\left(-\int_0^T\lambda_s\,dW_s-\frac{1}{2}\int_0^T\lambda_s^2\,ds\right)$$
e tome $d\mathbb{Q}=\zeta_T\,d\mathbb{P}$ no horizonte $[0,T]$. Então $\mathbb{Q}$ é equivalente a $\mathbb{P}$, e o processo
$$W_t^{\mathbb{Q}}=W_t+\int_0^t\lambda_s\,ds$$
é um movimento browniano sob $\mathbb{Q}$. Para $\lambda$ constante, a densidade se simplifica para $\zeta_T=\exp(-\lambda W_T-\frac{1}{2}\lambda^2T)$. No modelo de Black-Scholes com desvio da ação $\mu$, volatilidade $\sigma>0$ e taxa livre de risco $r$, escolher o preço de mercado do risco $\lambda=(\mu-r)/\sigma$ converte a dinâmica física $dS=\mu S\,dt+\sigma S\,dW$ na dinâmica neutra ao risco $dS=rS\,dt+\sigma S\,dW^{\mathbb{Q}}$ (ou $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$ com rendimento de dividendos $q$). Uma mudança de numéraire funciona de modo semelhante: quando os preços são divididos por um numéraire negociado positivo $N_t$, a razão $V_t/N_t$ é um martingal sob a medida associada a $N$. As hipóteses exigem $\lambda$ integrável, medidas equivalentes e ausência de arbitragem; se $\lambda=0$, as duas medidas coincidem.

## Teorema de Girsanov e mudança de numéraire: dedução e fórmulas centrais

O teorema de Girsanov é demonstrado verificando que $\zeta_t$ é um martingal positivo e aplicando a fórmula de Itô a $\zeta_t f(W_t,t)$ para mostrar que as esperanças sob $\mathbb{Q}$ correspondem a esperanças sob $\mathbb{P}$ ponderadas por $\zeta_T$. Sob $\mathbb{Q}$, a variação quadrática de $W^{\mathbb{Q}}$ é igual a $t$ e seus incrementos são gaussianos com média zero, logo é um movimento browniano. Para a ação, substitua $dW=dW^{\mathbb{Q}}-\lambda\,dt$ na EDE física:
$$\frac{dS}{S}=\mu\,dt+\sigma(dW^{\mathbb{Q}}-\lambda\,dt)=(\mu-\sigma\lambda)\,dt+\sigma\,dW^{\mathbb{Q}}.$$
Escolher $\lambda=(\mu-r)/\sigma$ faz o desvio $\mu-\sigma(\mu-r)/\sigma=r$, de modo que o preço descontado da ação $e^{-rt}S_t$ é um martingal local e, com integrabilidade, um martingal. Para um rendimento de dividendos $q$, o desvio-alvo é $r-q$ e $\lambda=(\mu-(r-q))/\sigma$. Sob o numéraire do mercado monetário $B_t=e^{rt}$, a medida é neutra ao risco; sob a medida a termo $T$ com numéraire o título de cupom zero $P(t,T)$, o preço a termo torna-se um martingal; sob um numéraire de moeda estrangeira, a taxa de juros estrangeira aparece como rendimento de dividendos. A mudança de numéraire altera os desvios, mas não a variação quadrática, de modo que as volatilidades permanecem inalteradas sob medidas equivalentes para modelos de difusão.

## Teorema de Girsanov e mudança de numéraire: exemplo resolvido e casos-limite

Suponha que uma ação tenha retorno esperado físico $\mu=10$ por cento, volatilidade $\sigma=20$ por cento e que a taxa livre de risco com capitalização contínua seja $r=4$ por cento. O preço de mercado do risco é
$$\lambda=\frac{\mu-r}{\sigma}=\frac{0,10-0,04}{0,20}=0,30.$$
Para uma trajetória amostral com $W_T=-1$ ao longo de $T=1$ ano, a densidade de Radon-Nikodym para a mudança de medida é
$$\zeta_T=\exp\left(-0,30(-1)-\frac{1}{2}(0,30)^2(1)\right)=e^{0,255}=1,2905.$$
Se a ação é negociada a 100 dólares e paga um rendimento de dividendos contínuo de 1 por cento, seu preço esperado neutro ao risco após um ano é
$$E^{\mathbb{Q}}[S_T]=100e^{(0,04-0,01)\times 1}=103,05\text{ dólares}.$$
No caso-limite $\lambda=0$, a densidade é identicamente um, as duas medidas coincidem e o desvio físico já é igual à taxa livre de risco. Para coeficientes constantes, a densidade permanece positiva para todo $W_T$ finito, refletindo a equivalência entre $\mathbb{P}$ e $\mathbb{Q}$.

## Contraexemplo e armadilhas comuns

A afirmação de que toda medida de probabilidade equivalente é neutra ao risco é falsa. Partindo da medida física com desvio $\mu=10$ por cento e tomando $\lambda=0$, a medida permanece inalterada, de modo que o preço descontado da ação tem desvio $\mu-r=6$ por cento em vez de zero e não é um martingal. Apenas a escolha particular $\lambda=(\mu-r)/\sigma=0,30$ remove o desvio excedente e produz a medida neutra ao risco. Ambas as medidas são equivalentes em horizontes finitos porque a densidade $\zeta_T>0$, mas apenas uma satisfaz a condição de martingal da precificação; este exemplo mostra por que o teorema de Girsanov especifica o ajuste do desvio em vez de afirmar que qualquer medida equivalente funciona.

### Erro comum

Um erro comum é pensar que mudar a medida altera a volatilidade da ação; para medidas equivalentes em uma difusão, a variação quadrática permanece inalterada e apenas o desvio muda no teorema de Girsanov. Outro erro é aplicar a fórmula da densidade com o sinal errado ou omitir a correção de Itô $-\frac{1}{2}\lambda^2T$, o que quebra a propriedade de martingal de $\zeta_t$. Em mudanças de numéraire, esquecer de converter o desvio do ativo, assim como o numéraire, causa precificação inconsistente, e usar um $\lambda$ não integrável pode violar as hipóteses do teorema.

## Conceitos relacionados

Esta aula se apoia em movimento browniano, movimento browniano geométrico e precificação neutra ao risco. Ela leva à medida neutra ao risco usada em Black-Scholes e na precificação por Monte Carlo, à medida a termo para derivativos de taxa de juros, à medida de câmbio para opções de Garman-Kohlhagen e ao arcabouço de precificação por martingais por trás dos teoremas fundamentais da precificação de ativos.
