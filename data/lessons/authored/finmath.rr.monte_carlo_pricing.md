# Precificação de opções por Monte Carlo e redução de variância

A precificação por Monte Carlo estima o valor de um derivativo simulando trajetórias sob a medida neutra ao risco, calculando a média dos pagamentos descontados e quantificando o erro amostral. Como a convergência é lenta, à taxa de um sobre a raiz quadrada do número de trajetórias, técnicas de redução de variância, como variáveis antitéticas e variáveis de controle, são usadas para diminuir o erro padrão com um orçamento de simulação fixo.

## Precificação de opções por Monte Carlo e redução de variância: definição e hipóteses

Sejam $Y_i$, para $i=1,\dots,n$, amostras independentes e identicamente distribuídas do pagamento descontado de uma simulação sob a medida neutra ao risco. O estimador de Monte Carlo é
$$\hat V_n=\frac{1}{n}\sum_{i=1}^{n}Y_i.$$
Ele é não viesado para o preço verdadeiro $V=E[Y]$, com variância finita $\sigma_Y^2$, e seu erro padrão é
$$SE(\hat V_n)=\frac{s_Y}{\sqrt{n}},$$
em que $s_Y$ é o desvio padrão amostral dos pagamentos simulados. Pelo teorema central do limite, um intervalo de confiança aproximado de 95 por cento é $\hat V_n\pm 1.96\,SE(\hat V_n)$ para $n$ grande. As variáveis antitéticas emparelham cada normal simulada $Z_i$ com $-Z_i$, produzindo pagamentos $Y_i(Z_i)$ e $Y_i(-Z_i)$ cuja média tem variância
$$\operatorname{Var}\left(\frac{Y(Z)+Y(-Z)}{2}\right)=\frac{\sigma_Y^2+\sigma_{Y}^2}{4}+\frac{2\operatorname{Cov}(Y(Z),Y(-Z))}{4}
=\frac{\sigma_Y^2}{2}(1+\rho_{\text{anti}}),$$
em que $\rho_{\text{anti}}$ é a correlação entre pagamentos emparelhados; para pares negativamente correlacionados, isso é menor que a variância $\sigma_Y^2/2$ de duas extrações independentes, e se $\rho_{\text{anti}}=-1$ a média do par tem variância nula. Uma variável de controle $X$ com esperança conhecida $\mu_X$ define
$$Y^*=Y-\beta(X-\mu_X),$$
que permanece não viesada para qualquer constante $\beta$. A variância $\operatorname{Var}(Y)-\beta\operatorname{Cov}(Y,X)+\beta^2\operatorname{Var}(X)$ é minimizada em
$$\beta^*=\frac{\operatorname{Cov}(Y,X)}{\operatorname{Var}(X)}.$$
As fórmulas pressupõem simulação correta sob a medida neutra ao risco, amostras independentes com variância finita e viés de discretização temporal desprezível. Quando o pagamento é não linear, a correlação antitética fica em geral entre menos um e um, de modo que a variância é reduzida, mas não eliminada; ao simular processos em tempo contínuo com Euler ou outra discretização, há também um viés determinístico de discretização que aumenta conforme o passo de tempo cresce e que é distinto do erro padrão de Monte Carlo.

## Precificação de opções por Monte Carlo e redução de variância: dedução e fórmulas centrais

A ausência de viés decorre da linearidade da esperança: $E[\hat V_n]=\frac{1}{n}\sum E[Y_i]=E[Y]=V$. Para amostras independentes, $\operatorname{Var}(\hat V_n)=\frac{1}{n^2}\sum_{i=1}^n\operatorname{Var}(Y_i)=\sigma_Y^2/n$, de modo que extrair a raiz quadrada fornece a fórmula do erro padrão; o desvio padrão amostral $s_Y$ estima $\sigma_Y$. O teorema central do limite justifica intervalos de confiança normais assintoticamente. Para variáveis antitéticas, defina $Z$ e $-Z$ como entradas normais padrão de uma simulação de trajetória. Cada uma tem a mesma variância $\sigma_Y^2$ e, por simetria sob a distribuição normal, a média do par é não viesada. A variância da média do par é $\frac{1}{4}[\operatorname{Var}(Y(Z))+\operatorname{Var}(Y(-Z))+2\operatorname{Cov}(Y(Z),Y(-Z))]=\frac{1}{2}\sigma_Y^2(1+\rho_{\text{anti}})$. Para um pagamento linear em $Z$, $Y(Z)=a+bZ$ e $Y(-Z)=a-bZ$ são perfeitamente negativamente correlacionados com $\rho=-1$, de modo que a média é constante $a$ e a variância se anula; um pagamento não linear tem correlação residual acima de menos um. Para a variável de controle, escreva $\operatorname{Var}(Y-\beta(X-\mu_X))=\operatorname{Var}(Y)-2\beta\operatorname{Cov}(Y,X)+\beta^2\operatorname{Var}(X)$. Derivando em relação a $\beta$, obtém-se $-2\operatorname{Cov}(Y,X)+2\beta\operatorname{Var}(X)=0$, logo $\beta^*=\operatorname{Cov}(Y,X)/\operatorname{Var}(X)$, e a segunda derivada $2\operatorname{Var}(X)>0$ confirma um mínimo. Na prática, $\beta$ é estimado a partir de simulações piloto ou de momentos analíticos; correlação nula dá $\beta^*=0$ e nenhuma redução de variância.

## Precificação de opções por Monte Carlo e redução de variância: exemplo resolvido e casos-limite

Suponha que um estimador de preço de opção por Monte Carlo use $n=10.000$ trajetórias independentes e tenha desvio padrão amostral $s=5$ dólares. O erro padrão é
$$SE=\frac{5}{\sqrt{10.000}}=\frac{5}{100}=0,05\text{ dólares}.$$
Um intervalo de confiança aproximado de 95 por cento tem semi-largura $1.96\times 0,05\approx 0,098$ dólares. Quanto às variáveis antitéticas, se um estimador de amostra única tem variância 100 e o emparelhamento antitético produz correlação $-0,50$ entre pagamentos emparelhados, a variância da média de um par é
$$\frac{100}{2}(1-0,50)=25,00,$$
comparada com variância 50 para duas extrações independentes; a média do par tem desvio padrão 5 em vez de 7,07. Com uma variável de controle cuja covariância com o pagamento é 60 e cuja própria variância é 100, o coeficiente ótimo é
$$\beta^*=\frac{60}{100}=0,60.$$
No caso-limite de correlação nula $\rho_{\text{anti}}=0$, os pares antitéticos têm variância $\sigma_Y^2/2$, a mesma de duas extrações independentes; para um pagamento linear perfeitamente negativamente correlacionado $\rho_{\text{anti}}=-1$, a média do par tem variância nula. No caso-limite $n=1$, o erro padrão é igual ao próprio desvio padrão do pagamento.

## Contraexemplo e armadilhas comuns

A afirmação de que dobrar o número de trajetórias simuladas reduz o erro padrão pela metade é falsa. O erro padrão escala como $1/\sqrt{n}$; com $s=5$ dólares e $n=10.000$ trajetórias, o erro padrão é 0,05 dólares, enquanto dobrar para $n=20.000$ trajetórias dá
$$SE=\frac{5}{\sqrt{20.000}}\approx 0,04\text{ dólares},$$
e não 0,025 dólares. Para reduzir o erro padrão pela metade, de 0,05 para 0,025 dólares, é preciso quadruplicar as trajetórias para $40.000$, pois $(1/2)^2=1/4$ na variância. O cálculo satisfaz a amostragem independente com variância finita e mostra a lenta taxa de convergência em raiz quadrada que motiva a redução de variância.

### Erro comum

Um erro comum é reportar o desvio padrão dos pagamentos simulados como erro padrão, esquecendo de dividir por $\sqrt{n}$, ou construir intervalos de confiança com o multiplicador errado ou com amostras insuficientes para a aproximação pelo teorema central do limite. Outro erro é supor que as variáveis antitéticas sempre reduzem a variância; se o pagamento não é monótono ou se o emparelhamento induz correlação positiva, a variância pode aumentar, de modo que a correlação negativa deve ser verificada. As variáveis de controle exigem conhecer exatamente a esperança da variável de controle e estimar $\beta$ sem viés, e combinar redução de variância com passos de tempo exige separar o viés de discretização do erro estatístico. Em uma simulação sob a medida neutra ao risco, usar o drift físico em vez do drift livre de risco ou neutro ao risco produz um preço viesado, independentemente de quantas trajetórias sejam simuladas.

## Conceitos relacionados

Esta aula se apoia na esperança neutra ao risco de Feynman-Kac, na simulação do movimento browniano geométrico e em métodos antitéticos de redução de variância. Ela conduz à precificação por Monte Carlo com volatilidade estocástica e volatilidade local, a métodos quasi-Monte Carlo e multinível, e às práticas de intervalo de confiança e análise de erro usadas para validar preços numéricos de derivativos.
