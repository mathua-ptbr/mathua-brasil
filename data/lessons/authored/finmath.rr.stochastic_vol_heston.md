# Volatilidade estocástica e o modelo de Heston

Os modelos de volatilidade estocástica permitem que a variância instantânea do ativo subjacente siga seu próprio processo de difusão, em vez de permanecer constante. O modelo de Heston usa um processo de variância de raiz quadrada com reversão à média, correlacionado com os retornos da ação, gerando efeitos de alavancagem e sorrisos de volatilidade, ao mesmo tempo que mantém fórmulas de precificação de Fourier tratáveis para opções europeias.

## Volatilidade estocástica e o modelo de Heston: definição e hipóteses

O modelo de Heston sob a medida neutra ao risco especifica o preço da ação $S_t$ e a variância instantânea $v_t$ por
$$\frac{dS_t}{S_t}=(r-q)\,dt+\sqrt{v_t}\,dW_t^S,\qquad
dv_t=\kappa(\theta-v_t)\,dt+\xi\sqrt{v_t}\,dW_t^v,$$
com $dW_t^S\,dW_t^v=\rho\,dt$. Os parâmetros são a velocidade de reversão à média $\kappa>0$, a variância de longo prazo $\theta>0$, a volatilidade da variância $\xi>0$ e a correlação $\rho\in[-1,1]$. O processo de variância é uma difusão de Cox-Ingersoll-Ross; sua esperança condicional é
$$E[v_t]=\theta+(v_0-\theta)e^{-\kappa t}.$$
A condição de Feller $2\kappa\theta\ge\xi^2$ é suficiente para que a variância permaneça estritamente positiva quando $v_0>0$; quando ela falha, a variância pode atingir zero. A correlação $\rho$ governa o efeito de alavancagem: um $\rho$ negativo faz com que as quedas no preço da ação coincidam com aumentos na variância, produzindo uma inclinação descendente na volatilidade implícita, enquanto $\xi$ e $\rho$ não nulos geram um sorriso. A covariância instantânea entre os retornos da ação e as variações da variância é
$$\operatorname{Cov}\left(\frac{dS_t}{S_t},dv_t\right)=\rho\xi v_t\,dt.$$
Os preços de opções europeias não têm forma fechada elementar em Heston, mas podem ser calculados por inversão de Fourier a partir da função característica do logaritmo do preço da ação ou resolvendo a EDP de precificação bidimensional para $V(S,v,t)$. O modelo assume parâmetros constantes, negociação contínua, ausência de saltos, difusões equivalentes para variância e ação, e uma medida neutra ao risco; o prêmio de risco da variância ou preço de mercado do risco de variância é frequentemente absorvido nos parâmetros de deriva sob a medida de precificação. Quando $\xi=0$, a variância é determinística e o modelo se reduz a um caso de Black-Scholes com dependência temporal, com variância seguindo $\theta+(v_0-\theta)e^{-\kappa t}$; quando $\rho=0$, não há correlação de alavancagem; quando $\xi$ e $\rho$ são ambos zero e $v_0=\theta$, o modelo se reduz a Black-Scholes com volatilidade constante $\sqrt{\theta}$.

## Volatilidade estocástica e o modelo de Heston: dedução e fórmulas centrais

A EDE da variância é o processo CIR, então tomar as esperanças de $dv_t=\kappa(\theta-v_t)dt+\xi\sqrt{v_t}dW_t^v$ produz a EDO linear $m_v'(t)=\kappa(\theta-m_v(t))$ para $m_v(t)=E[v_t]$. Resolvendo com $m_v(0)=v_0$, obtém-se $m_v(t)=\theta+(v_0-\theta)e^{-\kappa t}$. A condição de Feller decorre da classificação de fronteira do processo de Bessel quadrático associado ao CIR: comparar a deriva $\kappa\theta$ próxima de zero com o coeficiente de difusão $\xi^2v/2$ mostra que a deriva que afasta de zero domina quando $2\kappa\theta\ge\xi^2$, tornando o zero inatingível; caso contrário, o zero é atingível e pode ser refletor. Para a precificação de opções, a EDP de Heston é
$$V_t+\frac{1}{2}vS^2V_{SS}+\rho\xi vSV_{Sv}+\frac{1}{2}\xi^2vV_{vv}+(r-q)SV_S+\kappa(\theta-v)V_v-rV=0,$$
com payoff terminal $V(S,v,T)=\max(S-K,0)$ ou $(K-S)^+$ e condições de contorno apropriadas. Como a função característica de $\ln S_T$ é conhecida em forma fechada sob a estrutura afim do modelo de Heston, o preço da opção de compra pode ser obtido pela integral de inversão de Fourier de Gil-Pelaez ou Carr-Madan; isso é mais rápido e mais preciso do que resolver a EDP em duas dimensões. A covariância de alavancagem decorre diretamente da variação quadrática conjunta das duas EDEs: $\operatorname{Cov}(dS/S,dv)=\rho\xi v\,dt$. A superfície de volatilidade implícita produzida por Heston tem inclinação e estrutura temporal determinadas por $\rho,\xi,\kappa,\theta$ e $v_0$, razão pela qual o modelo consegue calibrar tanto o nível quanto a forma dos sorrisos de mercado melhor do que o Black-Scholes de volatilidade constante.

## Volatilidade estocástica e o modelo de Heston: exemplo resolvido e casos-limite

Suponha que um modelo de Heston tenha variância inicial $v_0=0,04$ (correspondendo a uma volatilidade inicial de 20 por cento), variância de longo prazo $\theta=0,09$ (volatilidade de longo prazo de 30 por cento), velocidade de reversão à média $\kappa=0,5$ e volatilidade da variância $\xi=0,30$. Após $t=2$ anos, a variância esperada é
$$E[v_2]=0,09+(0,04-0,09)e^{-0,5\times 2}=0,09-0,05e^{-1}=0,07.$$
A razão de Feller é
$$\frac{2\kappa\theta}{\xi^2}=\frac{2(0,5)(0,09)}{0,09}=1,00,$$
que excede um, então com $v_0>0$ a variância permanece estritamente positiva. Com correlação $\rho=-0,60$, a covariância instantânea entre os retornos da ação e as variações da variância no instante zero é
$$\rho\xi v_0=(-0,60)(0,30)(0,04)=-0,01.$$
A covariância negativa é o efeito de alavancagem: choques negativos na ação tendem a elevar a variância, o que aumenta o preço das opções de venda de queda e cria uma inclinação negativa na volatilidade implícita. No limite $t=0$, a variância esperada é igual a $v_0=0,04$; quando $t\to\infty$, ela se aproxima de $\theta=0,09$; quando $\xi=0$, a variância segue um caminho exponencial determinístico e o modelo se reduz ao caso de Black-Scholes com variância dependente do tempo.

## Contraexemplo e armadilhas comuns

A afirmação de que um modelo de Black-Scholes de volatilidade constante pode reproduzir um sorriso de volatilidade implícita não plano é falsa, e, da mesma forma, a afirmação de que Heston com $\xi>0$ e $\rho\ne0$ deve produzir um sorriso plano é falsa. Em Heston, o processo de variância aleatória e sua correlação com os retornos da ação tornam a distribuição neutra ao risco de $\ln S_T$ não normal, com caudas mais pesadas e assimetria; por exemplo, com $\rho=-0,60$ e $\xi=0,30$, movimentos de queda da ação estão associados a aumentos na variância, o que torna as opções de venda fora do dinheiro relativamente mais caras e produz volatilidade implícita crescente em strikes baixos. Os parâmetros satisfazem a positividade e a condição de Feller, mas a volatilidade implícita resultante de Black-Scholes varia com o strike, de modo que uma única volatilidade constante não pode igualar todas as opções cotadas. O contraexemplo respeita a dinâmica de Heston e isola a fonte do sorriso como variância estocástica e alavancagem, e não como violação da ausência de arbitragem.

### Erro comum

Um erro comum é confundir a variância $v_t$ com a volatilidade $\sqrt{v_t}$ ao substituir números na EDE de Heston ou ao comparar com cotações de volatilidade de Black-Scholes; uma volatilidade de 20 por cento corresponde a $v_0=0,04$, e não a $v_0=0,20$. Outro erro é supor que a condição de Feller é necessária para que o modelo seja bem posto; o processo de variância ainda tem solução não negativa quando $2\kappa\theta<\xi^2$, mas o zero se torna atingível e os esquemas numéricos devem tratar a fronteira. Um terceiro erro é usar um esquema de Euler grosseiro que permite variância negativa, produzindo volatilidades imaginárias para a ação; esquemas de truncamento total ou QE preservam a não negatividade. Por fim, o sinal da correlação importa: $\rho$ negativo corresponde à alavancagem de ações e a uma inclinação descendente, e não ascendente, e o prêmio de risco da variância deve ser refletido na deriva sob a medida de precificação.

## Conceitos relacionados

Esta aula se baseia no movimento browniano geométrico, no processo CIR de taxa curta e nos sorrisos de volatilidade implícita. Ela se conecta à volatilidade local e à equação de Dupire, aos métodos de Fourier e de simulação para precificação de opções exóticas, à calibração da superfície de volatilidade e à análise de swaps de variância e de arbitragem de volatilidade.
