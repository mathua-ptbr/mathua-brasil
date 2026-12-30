# Variáveis de controle e amostragem estratificada em simulação

Variáveis de controle e amostragem estratificada reduzem a variância de Monte Carlo explorando estrutura conhecida. Uma variável de controle usa uma variável aleatória correlacionada cuja esperança é conhecida para ajustar a estimativa da resposta sem introduzir viés. A amostragem estratificada divide o espaço de entrada em estratos e amostra cada estrato, removendo a variabilidade entre estratos do estimador. Ambas as técnicas podem reduzir substancialmente a variância para o mesmo orçamento computacional.

## Definição e notação

Seja $Y$ uma resposta de simulação com média desconhecida $\mu_Y$ e seja $X$ uma variável de controle com média exata conhecida $\mu_X$. A partir de uma amostra com médias $\bar Y$ e $\bar X$, o estimador por variável de controle é
$$\hat\mu_{\text{CV}} = \bar Y + \beta(\mu_X - \bar X).$$
Como $\mathbb{E}[\bar X] = \mu_X$ e $\mathbb{E}[\bar Y] = \mu_Y$, o estimador é não viesado para todo $\beta$ fixo ou independente da amostra: $\mathbb{E}[\hat\mu_{\text{CV}}] = \mu_Y + \beta(\mu_X - \mu_X) = \mu_Y$. Sua variância é
$$\operatorname{Var}(\hat\mu_{\text{CV}}) = \operatorname{Var}(\bar Y) + \beta^2 \operatorname{Var}(\bar X) + 2\beta \operatorname{Cov}(\bar Y, \bar X).$$
Minimizando em relação a $\beta$, obtém-se o valor ótimo $\beta^* = -\operatorname{Cov}(\bar Y,\bar X)/\operatorname{Var}(\bar X)$, que, para variâncias por replicação, fornece a variância residual
$$\operatorname{Var}(Y + \beta^*(X-\mu_X)) = v(1 - \rho^2),$$
em que $v = \operatorname{Var}(Y)$ e $\rho = \operatorname{Corr}(Y,X)$. O fator de redução é $1-\rho^2$, de modo que correlação próxima de um remove a maior parte da variância, enquanto correlação nula não traz redução alguma.

Para a amostragem estratificada, divida uma população em $K$ estratos disjuntos de igual probabilidade, com variância intrastrato $v$, e retire $n_i$ amostras independentes de cada estrato. O estimador da média estratificada $\sum_i w_i \bar Y_i$ com pesos iguais $w_i = 1/K$ tem variância
$$\operatorname{Var}(\bar Y_{\text{st}}) = \sum_{i=1}^{K} w_i^2 \frac{v}{n_i} = \frac{v}{K n_i}$$
quando todos os estratos têm pesos iguais e tamanhos de amostra iguais. Seu erro padrão é $\sqrt{v/(K n_i)}$.

## Hipóteses e dedução

As variáveis de controle pressupõem que a média $\mu_X$ é conhecida exatamente por teoria ou por cálculo prévio independente, que $X$ é observado nas mesmas replicações de simulação que $Y$ e que os coeficientes são escolhidos sem usar os mesmos dados de modo a viesar a estimação, ou que coeficientes estimados são tratados com correções apropriadas de tamanho de amostra. Para as fórmulas simples de variância, pressupõe-se que os pares $(X_i,Y_i)$ são independentes entre replicações e identicamente distribuídos. A amostragem estratificada pressupõe que os estratos particionam a distribuição de entrada com pesos conhecidos, que as amostras em estratos diferentes são independentes e que há estimativas de variância intrastrato disponíveis; as fórmulas de variâncias iguais e pesos iguais exigem essas simetrias.

A ausência de viés do estimador por variável de controle decorre da linearidade da esperança. Sua expansão de variância decorre da bilinearidade da variância e da covariância. Minimizar a quadrática $v_Y + 2\beta \operatorname{Cov}(Y,X) + \beta^2 v_X$ igualando a derivada $2\operatorname{Cov}(Y,X) + 2\beta v_X = 0$ a zero fornece $\beta^* = -\operatorname{Cov}(Y,X)/v_X$. Substituindo de volta, obtém-se $v_Y - \operatorname{Cov}(Y,X)^2/v_X = v_Y(1 - \rho^2)$, pois $\rho^2 = \operatorname{Cov}(Y,X)^2/(v_Y v_X)$. Quando $\rho = 0$, a variável de controle é não correlacionada e não pode ajudar; quando $|\rho| = 1$, a variância residual se anularia em aritmética exata, embora na prática efeitos de amostra finita impeçam o zero exato.

Para a amostragem estratificada, a variância total do estimador se decompõe em soma ponderada das variâncias dos estimadores intrastrato mais a variância entre estratos. Como a média de um estrato é estimada separadamente em cada estrato e ponderada pela probabilidade conhecida do estrato, a variância entre estratos é eliminada em relação à amostragem aleatória simples. Com $K$ estratos de igual probabilidade, cada peso é $1/K$ e a variância de cada média amostral de estrato é $v/n_i$, de modo que multiplicar por $(1/K)^2$ e somar $K$ termos dá $K(1/K^2)(v/n_i) = v/(K n_i)$. Comparado com a amostragem não estratificada com amostra total $K n_i$ e variância $v/(K n_i)$, o ganho nesse cenário de variâncias intrastrato iguais surge quando os estratos diferem em médias ou variâncias; a fórmula também mostra que o erro padrão diminui como $1/\sqrt{K n_i}$.

## Algoritmo e exemplo resolvido

Para uma variável de controle, durante cada replicação de simulação registre tanto $Y_r$ quanto o controle $X_r$; calcule as médias amostrais e a covariância ou use um $\beta$ obtido teoricamente; forme $\bar Y + \beta(\mu_X - \bar X)$ e estime sua variância a partir dos valores ajustados $Y_r + \beta(X_r - \mu_X)$ ou do fator $(1-\rho^2)$. Para a amostragem estratificada, escolha estratos que cubram a distribuição de entrada, aloque os tamanhos de amostra (proporcional ou ótima), simule independentemente dentro de cada estrato, calcule as médias ponderadas dos estratos e some os pesos; estime o erro padrão por $\sqrt{v/(K n_i)}$ quando houver simetria ou pela fórmula geral de variância ponderada.

Exemplo resolvido. Um estimador por variável de controle tem média bruta de resposta $\bar Y = 50$, média do controle $\bar X = 15$, esperança conhecida do controle $\mu_X = 20$ e coeficiente $\beta = 0,5$. A estimativa ajustada é
$$\hat\mu_{\text{CV}} = 50 + 0,5(20 - 15) = 50 + 2,50 = 52,50.$$

Se a variância da resposta é $v = 100$ e a correlação com a variável de controle é $\rho = 0,60$, a variância residual ótima da variável de controle é
$$v(1 - \rho^2) = 100(1 - 0,60^2) = 100(1 - 0,36) = 64,00.$$
A variância é reduzida em 36 por cento em relação a 100.

Para a amostragem estratificada com $K = 4$ estratos iguais, variância intrastrato $v = 80$ e $n_i = 5$ amostras por estrato, a variância do estimador é $80/(4 \times 5) = 4$ e o erro padrão é
$$\mathrm{SE} = \sqrt{\frac{80}{4 \times 5}} = \sqrt{4} = 2,0000.$$

## Contraexemplo

Uma variável de controle com sinal de correlação errado ou coeficiente estimado pode aumentar a variância. Se a correlação é $\rho = -0,5$ e se usa incorretamente um $\beta$ positivo compatível com o sinal de menos em $\beta(\mu_X-\bar X)$, o termo de variância $2\beta \operatorname{Cov}(Y,X)$ pode tornar-se positivo e elevar a variância residual acima de $v$. Mesmo com correlação válida, usar um $\beta$ grande e arbitrário aumenta a variância por causa do termo $\beta^2 v_X$; a magnitude ótima casa proporcionalmente a covariância com a variância. Estimar $\beta$ a partir da mesma amostra que estima a média introduz viés de amostra pequena se não houver cuidado, embora assintoticamente a abordagem permaneça consistente.

Um segundo contraexemplo é aplicar a fórmula de pesos iguais $v/(K n_i)$ a estratos com probabilidades desiguais ou variâncias intrastrato desiguais. Suponha dois estratos com probabilidades 0,9 e 0,1 e variâncias intrastrato 100 e 1; ponderar cada um por $1/2$ em vez de 0,9 e 0,1 fornece um alvo ponderado por estrato viesado e uma variância incorreta. A variância estratificada geral é $\sum_i w_i^2 v_i/n_i$, que se reduz à fórmula simples apenas quando pesos e variâncias são iguais. Do mesmo modo, se as amostras dentro de um estrato são correlacionadas, o termo $v/n_i$ subestima a variância verdadeira.

## Erros comuns

Os estudantes frequentemente confundem o sinal do ajuste da variável de controle ou escrevem $\bar Y + \beta(\bar X - \mu_X)$ com $\beta$ positivo quando o coeficiente ótimo é o negativo da covariância. Como $\bar Y$ e $\bar X$ tendem a se mover juntos quando positivamente correlacionados, subtrair o excesso $\bar X - \mu_X$ reduz a variância; o estimador é $\bar Y - \beta_{\text{positivo}}(\bar X - \mu_X)$ quando $\beta_{\text{positivo}} = \operatorname{Cov}(Y,X)/\operatorname{Var}(X)$. Nossa fórmula com $\beta$ como coeficiente com sinal usa $\beta(\mu_X-\bar X)$.

Outro erro é usar a média amostral observada $\bar X$ como o próprio $\mu_X$. Se $\mu_X$ é substituído pela média dos dados da mesma amostra, o termo de correção se torna identicamente nulo e a variável de controle não tem efeito; $\mu_X$ deve ser uma constante conhecida externamente ou estimada a partir de dados independentes.

Na amostragem estratificada, os estudantes esquecem de elevar os pesos ao quadrado ou usam o tamanho total da amostra $N = K n_i$ diretamente em $v/(K n_i)$ em vez de $v/N$; quando os estratos têm médias diferentes, a variância da estratificação difere de $v/N$ pela remoção da variância entre estratos, e reportar a fórmula simples intrastrato como exata para estratos desiguais é inválido. Por fim, usar as mesmas amostras para escolher os estratos e estimar o erro subestima a incerteza.

## Conceitos relacionados

Variáveis de controle e amostragem estratificada são técnicas de redução de variância de Monte Carlo relacionadas à regressão e à esperança condicional. Elas se apoiam na covariância e na variância de somas ponderadas, conectam-se a números aleatórios comuns e variáveis antitéticas e alimentam a análise de saída de simulação para modelos de filas e de confiabilidade.
