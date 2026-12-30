# Modelos de taxa curta: Vasicek e Cox-Ingersoll-Ross

Os modelos de taxa curta descrevem a taxa livre de risco instantânea como uma difusão estocástica e implicam toda a curva de juros de cupom zero por meio da precificação de títulos. O modelo de Vasicek usa um processo gaussiano de Ornstein-Uhlenbeck que permite taxas negativas, enquanto o modelo de Cox-Ingersoll-Ross usa uma difusão de raiz quadrada que pode manter a taxa curta não negativa sob a condição de Feller.

## Modelos de taxa curta de Vasicek e CIR: definição e hipóteses

O modelo de Vasicek especifica a taxa curta $r_t$ sob uma medida de probabilidade como
$$dr_t=\kappa(\theta-r_t)\,dt+\sigma\,dW_t,$$
em que $\kappa>0$ é a velocidade de reversão à média, $\theta$ é a taxa média de longo prazo, $\sigma>0$ é a volatilidade da taxa e $W_t$ é o movimento browniano. Sua esperança condicional é
$$E[r_t]=\theta+(r_0-\theta)e^{-\kappa t},$$
e sua variância condicional é $\frac{\sigma^2}{2\kappa}(1-e^{-2\kappa t})$. Como a distribuição é gaussiana para todo $t>0$, Vasicek atribui probabilidade positiva a taxas de juros negativas. O modelo de Cox-Ingersoll-Ross modifica o coeficiente de difusão para
$$dr_t=\kappa(\theta-r_t)\,dt+\sigma\sqrt{r_t}\,dW_t,$$
com $\kappa,\theta,\sigma>0$. Ele compartilha a mesma fórmula de média condicional, mas mantém $r_t\ge0$ quando $r_0\ge0$ e a condição de Feller
$$2\kappa\theta\ge\sigma^2$$
é satisfeita; quando a desigualdade é estrita, a origem é inacessível e a taxa permanece estritamente positiva. Ambos os modelos são modelos de estrutura a termo afins: os preços de títulos de cupom zero têm a forma $P(t,T)=A(t,T)e^{-B(t,T)r_t}$ com funções explícitas de $\kappa,\theta,\sigma$ e do vencimento. Para Vasicek com preço de mercado do risco nulo, $B=(1-e^{-\kappa T})/\kappa$ e $\ln A=(\theta-\sigma^2/(2\kappa^2))(B-T)-\sigma^2B^2/(4\kappa)$ em $t=0$. As fórmulas pressupõem parâmetros constantes, difusão de Markov e mercados de títulos sem atrito; elas não se ajustam a uma curva de juros inicial arbitrária sem calibração ou deriva dependente do tempo.

## Modelos de taxa curta de Vasicek e CIR: dedução e fórmulas centrais

Tomando as esperanças da EDE de Vasicek, obtém-se a equação diferencial ordinária $m'(t)=\kappa(\theta-m(t))$ para $m(t)=E[r_t]$ com $m(0)=r_0$. Separando as variáveis e integrando, obtém-se $m(t)=\theta+(r_0-\theta)e^{-\kappa t}$, de modo que a taxa esperada decai geometricamente em direção a $\theta$ com meia-vida $\ln 2/\kappa$. Resolvendo a EDE explicitamente, obtém-se
$$r_t=\theta+(r_0-\theta)e^{-\kappa t}+\sigma\int_0^t e^{-\kappa(t-s)}\,dW_s,$$
cuja integral estocástica é gaussiana com variância $\sigma^2\int_0^t e^{-2\kappa(t-s)}ds=\frac{\sigma^2}{2\kappa}(1-e^{-2\kappa t})$. Para a precificação de títulos, substitui-se a forma afim $P(t,T)=A(\tau)e^{-B(\tau)r_t}$ com $\tau=T-t$ na EDP de precificação de Vasicek e igualam-se os coeficientes de $r_t$ para obter $B'(\tau)=1-\kappa B(\tau)$ e uma EDO escalar para $\ln A$. Resolvendo com $B(0)=0$, obtém-se $B=(1-e^{-\kappa\tau})/\kappa$ e o $\ln A$ indicado. Para CIR, a mesma forma afim leva a equações de Riccati diferentes, porque o coeficiente de difusão é $\sigma^2r_t$, produzindo $B(\tau)=2(e^{\gamma\tau}-1)/(( \gamma+\kappa)(e^{\gamma\tau}-1)+2\gamma)$ com $\gamma=\sqrt{\kappa^2+2\sigma^2}$. A classificação de fronteira do Bessel quadrático mostra que $r_t$ não pode atingir zero quando $2\kappa\theta\ge\sigma^2$; quando a desigualdade falha, a origem é atingível e o processo pode passar tempo em zero.

## Modelos de taxa curta de Vasicek e CIR: exemplo resolvido e casos de fronteira

Suponha que um modelo de Vasicek tenha taxa curta atual de 5 por cento, média de longo prazo de 6 por cento e velocidade de reversão à média $\kappa=0.5$ por ano. Após $t=2$ anos, a taxa curta esperada é
$$E[r_2]=6+(5-6)e^{-0.5\times 2}=6-e^{-1}=5.63\text{ por cento}.$$
A taxa esperada percorre a maior parte do caminho em direção à média de longo prazo ao longo de quatro meias-vidas de reversão à média. Para um modelo CIR com $\kappa=0.5$, $\theta=0.06$ e $\sigma=0.20$, a razão de Feller é
$$\frac{2\kappa\theta}{\sigma^2}=\frac{2(0.5)(0.06)}{0.04}=1.50,$$
que excede um, de modo que a origem é inacessível e a taxa curta CIR permanece estritamente positiva. No limite $\kappa\to0$, a EDE de Vasicek torna-se movimento browniano com deriva $\theta$ e sem reversão à média, enquanto a fórmula da esperança tende a $r_0+\theta t$; quando $t=0$, a taxa esperada é igual à taxa atual em ambos os modelos.

## Contraexemplo e armadilhas comuns

A afirmação de que o modelo de Vasicek garante taxas de juros não negativas é falsa. Para qualquer $t>0$, a taxa de Vasicek é normalmente distribuída com média $E[r_t]$ e variância positiva $\frac{\sigma^2}{2\kappa}(1-e^{-2\kappa t})$. Mesmo quando $r_0=1$ por cento, $\theta=1$ por cento e $\kappa=0.5$, uma volatilidade positiva como $\sigma=5$ por cento dá probabilidade positiva ao evento $r_t<0$, porque a densidade normal é positiva em toda a reta real. O modelo satisfaz sua EDE com parâmetros positivos constantes; a probabilidade de taxa negativa é uma característica estrutural, não um erro de calibração. O modelo CIR resolve isso usando $\sigma\sqrt{r_t}$ com a condição de Feller, enquanto Vasicek não o faz.

### Erro comum

Um erro comum é confundir a condição de Feller com a existência do processo CIR: a difusão de raiz quadrada tem solução não negativa sem a desigualdade, mas a fronteira em zero é atingível quando $2\kappa\theta<\sigma^2$ e a taxa pode atingir zero, o que é problemático para taxas negativas e algumas fórmulas de precificação. Outro erro é usar os mesmos coeficientes afins de título para Vasicek e CIR, ainda que as equações de Riccati do CIR sejam diferentes por causa do termo de difusão $\sigma^2r_t$. Por fim, a fórmula da esperança fornece a taxa média, não a curva de juros inteira; os preços de títulos exigem as funções afins $A$ e $B$ e uma hipótese sobre o preço de mercado do risco.

## Conceitos relacionados

Esta aula baseia-se em equações diferenciais estocásticas, na curva de taxa à vista e na precificação afim de títulos. Ela conduz à calibração sem arbitragem de Hull-White, a modelos de taxa curta multifatoriais, ao processo de variância CIR dentro do modelo de Heston e a modelos estruturais de risco de crédito que usam processos de difusão para o valor da firma.
