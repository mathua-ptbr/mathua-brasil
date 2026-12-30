# Modelo de precificação de ativos de capital e beta de mercado

O modelo de precificação de ativos de capital expressa o retorno excedente esperado de um ativo como compensação apenas pelo risco sistemático de mercado. O beta de mercado mede quão fortemente um ativo covaria com a carteira de mercado, e a linha do mercado de títulos transforma esse beta em um retorno esperado exigido.

## Modelo de precificação de ativos de capital e beta: definição e hipóteses

Seja $R_f$ o retorno livre de risco, $R_m$ o retorno da carteira de mercado e $R_i$ o retorno de um ativo. O beta de mercado do ativo $i$ é
$$\beta_i=\frac{\operatorname{Cov}(R_i,R_m)}{\operatorname{Var}(R_m)},$$
com $\operatorname{Var}(R_m)>0$. O modelo de precificação de ativos de capital afirma que
$$E[R_i]=R_f+\beta_i\left(E[R_m]-R_f\right).$$
O alfa de Jensen é o retorno excedente realizado ou previsto em relação a esse retorno exigido, $\alpha_i=E[R_i]-R_f-\beta_i(E[R_m]-R_f)$. O modelo pressupõe investidores com média-variância e expectativas homogêneas, mercados sem fricções, um único período e empréstimo e aplicação livres de risco, de modo que a carteira de mercado é a carteira tangente. Quando $\beta_i=1$, o ativo tem o retorno esperado de mercado; quando $\beta_i=0$, tem retorno esperado $R_f$; e beta negativo dá retorno esperado abaixo de $R_f$. A volatilidade total não entra na fórmula uma vez fixado o beta.

## Modelo de precificação de ativos de capital e beta: dedução e fórmulas centrais

Em um equilíbrio de média-variância, todo investidor detém a mesma carteira tangente, de modo que, no agregado, a carteira de mercado é essa carteira tangente. A condição de primeira ordem para a escolha ótima de carteira diz que o retorno excedente esperado de qualquer ativo é proporcional à sua covariância com a carteira de mercado: $E[R_i]-R_f=\lambda\operatorname{Cov}(R_i,R_m)$ para um preço de risco comum $\lambda$. Aplicando a mesma condição ao próprio mercado, obtém-se $E[R_m]-R_f=\lambda\operatorname{Var}(R_m)$. Dividindo as duas equações, elimina-se $\lambda$ e obtém-se
$$E[R_i]-R_f=\frac{\operatorname{Cov}(R_i,R_m)}{\operatorname{Var}(R_m)}\left(E[R_m]-R_f\right)=\beta_i(E[R_m]-R_f).$$
Isso demonstra a linha do mercado de títulos. O beta também é o coeficiente angular da regressão dos retornos excedentes do ativo sobre os retornos excedentes do mercado, de modo que captura apenas a comovimentação com o mercado, e não a variância isolada.

## Modelo de precificação de ativos de capital e beta: exemplo resolvido e casos-limite

Suponha que a taxa livre de risco seja 3 por cento, o retorno esperado de mercado seja 9 por cento e um ativo tenha beta 1,2. O CAPM dá
$$E[R_i]=3+1.2(9-3)=10.20\text{ por cento}.$$
Se o ativo tiver efetivamente retornado 11,5 por cento no período, seu alfa de Jensen é
$$\alpha=11.5-10.20=1.30\text{ por cento}.$$
O alfa positivo indica que o retorno realizado superou a compensação exigida pelo seu risco sistemático. Como segunda verificação, um ativo com covariância 0,03 com o mercado e variância de mercado 0,05 tem beta 0,60; um ativo de beta zero tem retorno exigido igual à taxa livre de risco, independentemente de sua volatilidade total.

## Contraexemplo e armadilhas comuns

A afirmação de que uma ação de alta volatilidade deve ter um retorno esperado alto sob o CAPM é falsa. O beta mede o risco sistemático, não o risco total. Considere uma ação com volatilidade anual de 60 por cento, mas covariância zero com o mercado, porque seus movimentos são inteiramente determinados por notícias idiossincráticas. Seu beta é zero, então o CAPM atribui retorno esperado igual à taxa livre de risco, ainda que sua volatilidade total seja muito alta. Um investidor de média-variância pode diversificar o componente idiossincrático, de modo que o mercado não paga prêmio por ele. O exemplo respeita a variância de mercado positiva e mostra por que volatilidade total e beta são distintos.

### Erro comum

Um erro comum é calcular o beta como a razão entre a volatilidade do ativo e a volatilidade do mercado, omitindo a correlação, ou usar variância em vez de covariância. Outro erro é esquecer de subtrair a taxa livre de risco do retorno de mercado ao calcular o prêmio de risco de mercado, e um terceiro é tratar o alfa de Jensen como arbitragem livre de risco, quando ele pode refletir erro de estimação, fatores omitidos ou sorte em um único período.

## Conceitos relacionados

Esta aula se apoia na fronteira eficiente e na separação em dois fundos, e na covariância do risco de carteira. Ela leva a índices de desempenho como as medidas de Sharpe e Treynor, à teoria de precificação por arbitragem multifatorial e a testes empíricos de precificação de ativos sobre a linha do mercado de títulos.
