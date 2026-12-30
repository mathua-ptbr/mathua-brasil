# Razão de Sharpe, razão de Sortino e razão de informação

As razões de desempenho reescalam o retorno médio por uma medida de risco, de modo que estratégias com diferentes alavancagens ou volatilidades possam ser comparadas. A razão de Sharpe usa a volatilidade total, a razão de Sortino penaliza apenas o desvio negativo e a razão de informação mede o retorno ativo por unidade de erro de rastreamento em relação a um benchmark.

## Razões de Sharpe, Sortino e informação: definição e hipóteses

Seja $R_p$ o retorno da carteira e $R_f$ a taxa livre de risco. A razão de Sharpe é
$$SR=\frac{R_p-R_f}{\sigma_p},$$
em que $\sigma_p>0$ é o desvio padrão dos retornos. A razão de Sortino substitui a volatilidade total pelo desvio negativo $\sigma_{\text{down}}>0$ medido em relação a um retorno-alvo $T$:
$$Sortino=\frac{R_p-T}{\sigma_{\text{down}}}.$$
A razão de informação compara os retornos da carteira e do benchmark $R_p,R_b$ usando o erro de rastreamento $TE>0$, o desvio padrão dos retornos ativos:
$$IR=\frac{R_p-R_b}{TE}.$$
As três razões exigem denominadores positivos e frequência de retorno, moeda e capitalização consistentes. Quando o retorno excedente é zero, as razões de Sharpe e de informação são zero, e quando a carteira é igual ao seu benchmark o erro de rastreamento é zero e a razão de informação é indefinida, e não zero. A razão de Sharpe é o coeficiente angular da reta de alocação de capital; a razão de Sortino ignora a volatilidade positiva por construção.

## Razões de Sharpe, Sortino e informação: dedução e fórmulas centrais

Para a razão de Sharpe, considere a reta que vai do ponto livre de risco $(0,R_f)$ ao ponto da carteira $(\sigma_p,R_p)$ no espaço risco-retorno. Seu coeficiente angular é $(R_p-R_f)/\sigma_p$, de modo que maximizar a razão de Sharpe escolhe a carteira tangente na fronteira eficiente. A razão de Sortino aplica a mesma lógica de coeficiente angular, mas substitui o eixo horizontal pelo desvio negativo, que é igual a $\sqrt{E[\min(R-T,0)^2]}$ quando medido em torno do alvo $T$; apenas os retornos abaixo de $T$ contribuem, de modo que grandes retornos positivos não aumentam o denominador. A razão de informação é a razão do tipo estatística t entre o retorno ativo médio e seu proxy de erro padrão, pois o retorno ativo tem média $R_p-R_b$ e desvio padrão igual ao erro de rastreamento. Sob escala comum de retorno e risco por alavancagem, as razões de Sharpe e de informação permanecem inalteradas porque numerador e denominador escalam juntos.

## Razões de Sharpe, Sortino e informação: exemplo resolvido e casos-limite

Suponha que uma carteira rendeu 12 por cento com volatilidade de 15 por cento, a taxa livre de risco foi de 3 por cento, o desvio negativo foi de 8 por cento e o benchmark rendeu 9 por cento com erro de rastreamento de 4 por cento. Então
$$SR=\frac{12-3}{15}=0{,}60,\qquad Sortino=\frac{12-3}{8}=1{,}12,\qquad IR=\frac{12-9}{4}=0{,}75.$$
Cada razão usa o mesmo conceito de retorno excedente, mas um denominador de risco diferente. Se a carteira rendesse exatamente a taxa livre de risco, convém verificar os três numeradores: as razões de Sharpe e de Sortino seriam zero, enquanto a razão de informação seria zero apenas se o benchmark também rendesse a taxa livre de risco. Com erro de rastreamento zero e retorno ativo não nulo, a razão de informação diverge no limite, o que sinaliza uma razão indefinida, e não uma medida de habilidade infinita.

## Contraexemplo e armadilhas comuns

A afirmação de que uma razão de Sharpe mais alta sempre significa melhor desempenho para todo investidor é falsa quando as distribuições de retorno são assimétricas. Considere duas estratégias com taxa livre de risco de 2 por cento. A estratégia A tem retorno de 10 por cento, volatilidade de 10 por cento e desvio negativo de 9 por cento, de modo que sua razão de Sharpe é 0,80 e sua razão de Sortino é $8/9\approx 0{,}89$. A estratégia B tem retorno de 8 por cento, volatilidade de 8 por cento e desvio negativo de 3 por cento, de modo que sua razão de Sharpe é 0,75, mas sua razão de Sortino é $6/3=2{,}00$. A razão de Sharpe classifica A em primeiro lugar, enquanto a razão de Sortino classifica B em primeiro lugar, e ambos os conjuntos de denominadores são positivos. A classificação depende de qual dimensão de risco o investidor considera relevante.

### Erro comum

Um erro comum é calcular a razão de Sortino com a volatilidade total como denominador ou com o retorno bruto em vez do retorno acima do alvo. Outro erro é anualizar uma razão de Sharpe multiplicando pela raiz quadrada do número de períodos sem usar retornos não sobrepostos, ou dividir por um erro de rastreamento zero quando a carteira replica o benchmark. As razões ajustadas ao risco também devem comparar estratégias com o mesmo horizonte de medição e a mesma frequência de retorno.

## Conceitos relacionados

Esta aula se apoia no modelo de precificação de ativos de capital, na utilidade média-variância e no risco de carteira. Ela é usada na avaliação de desempenho, na seleção de gestores e na comparação de estratégias ativas com benchmarks, e se conecta à otimização por erro de rastreamento na construção de carteiras.
