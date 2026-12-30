# Fronteira eficiente e separação de dois fundos

A fronteira eficiente é o conjunto de carteiras que oferecem o maior retorno esperado para cada nível de volatilidade. Com um ativo livre de risco, toda carteira eficiente é uma combinação de caixa e da carteira tangente sobre a fronteira de risco, o que constitui o conteúdo da separação de dois fundos.

## Fronteira eficiente e separação de dois fundos: definição e hipóteses

Suponha que as carteiras de risco tenham retorno esperado $\mu_p$ e volatilidade $\sigma_p>0$, com um conjunto viável determinado pelas médias dos ativos e pela matriz de covariância. Uma carteira é eficiente se nenhuma outra carteira viável tiver pelo menos o mesmo retorno esperado com menor volatilidade. Com um ativo livre de risco rendendo $r_f$ e volatilidade zero, a reta de alocação de capital que passa por uma carteira tangente $T$ com média $\mu_T$ e volatilidade $\sigma_T$ tem
$$E[R_p]=r_f+y(\mu_T-r_f),\qquad \sigma_p=y\sigma_T,$$
onde $y\in\mathbb{R}$ é a fração investida na carteira tangente e $1-y$ é investida no ativo livre de risco. A separação de dois fundos afirma que toda carteira sobre essa reta é uma combinação do ativo livre de risco e de $T$; a aversão ao risco escolhe $y$, enquanto a própria carteira tangente não depende da aversão ao risco. A carteira tangente maximiza o índice de Sharpe $(\mu_T-r_f)/\sigma_T$. A construção pressupõe mercados sem fricções, empréstimo e tomada de empréstimo irrestritos à taxa $r_f$ e preferências média-variância; restrições à tomada de empréstimo limitam $y\le 1$.

## Fronteira eficiente e separação de dois fundos: dedução e fórmulas centrais

Eliminando $y$ das equações de retorno e volatilidade, obtém-se
$$E[R_p]=r_f+\frac{\mu_T-r_f}{\sigma_T}\sigma_p=r_f+S_T\sigma_p,$$
que é uma reta no espaço $(\sigma,E[R])$ cujo coeficiente angular é o índice de Sharpe da carteira tangente. Para um retorno esperado alvo $R$ com $r_f<R<\mu_T$, resolva $R=r_f+y(\mu_T-r_f)$ para obter
$$y=\frac{R-r_f}{\mu_T-r_f}.$$
Como a volatilidade é linear em $y$ quando o ativo livre de risco tem volatilidade zero, a volatilidade da carteira resultante é $y\sigma_T$. Para deduzir a tangência, maximize $(\mu_T-r_f)/\sigma_T$ sobre os pesos de risco; as condições de primeira ordem fazem a reta tangente a partir de $(0,r_f)$ tocar a fronteira de risco no ponto em que a razão marginal de retorno por risco iguala o coeficiente angular.

## Fronteira eficiente e separação de dois fundos: exemplo resolvido e casos-limite

Suponha que a taxa livre de risco seja 2 por cento, que a carteira tangente tenha retorno esperado de 10 por cento e volatilidade de 20 por cento, e que um investidor tenha como alvo um retorno esperado de 8 por cento. A separação de dois fundos exige
$$y=\frac{8-2}{10-2}=0,75,$$
de modo que o investidor coloca 75,00 por cento na carteira tangente e o restante no ativo livre de risco. A volatilidade da carteira é então
$$\sigma_p=0,75\times 20=15,00\text{ por cento},$$
e o índice de Sharpe da carteira tangente é $(10-2)/20=0,40$. No caso-limite $R=r_f$, o peso $y$ é zero e a volatilidade é zero; em $R=\mu_T$, o peso é um e a volatilidade é igual a 20 por cento. Se $y>1$ for permitido, o investidor toma empréstimo à taxa $r_f$ para alavancar a carteira tangente e se move mais adiante sobre a mesma reta.

## Contraexemplo e armadilhas comuns

A separação de dois fundos falha se a tomada de empréstimo for proibida e o investidor exigir um retorno alvo acima do retorno da carteira tangente. Com $y\le 1$, o ponto sobre a reta de alocação de capital com $y=1,25$ é inviável, de modo que o investidor não pode alcançar esse retorno por uma combinação apenas de posições compradas de caixa e da carteira tangente; a fronteira efetiva torna-se um segmento de reta que termina no ponto de tangência, seguido por um segmento curvo da fronteira de risco. A afirmação de que a separação de dois fundos vale para todos os retornos alvo exige, portanto, a capacidade de tomar empréstimo à taxa livre de risco.

### Erro comum

Um equívoco comum é que a carteira tangente muda com a aversão ao risco do investidor. Sob a separação de dois fundos, a carteira tangente é determinada pelos retornos esperados, pelas covariâncias e pela taxa livre de risco; a aversão ao risco altera apenas a alocação $y$ entre caixa e tangência. Outro erro é tratar o ramo inferior da fronteira de risco como eficiente, ainda que ele forneça menor retorno esperado para a mesma volatilidade, e um terceiro é calcular a volatilidade da carteira como $y+\sigma_T$ em vez de $y\sigma_T$.

## Conceitos relacionados

Esta aula baseia-se na otimização média-variância de Markowitz e no índice de Sharpe. Ela fornece a lógica de separação por trás do modelo de precificação de ativos de capital e orienta como a aversão ao risco entra na escolha de carteira por meio da alocação em caixa, e não por meio dos pesos de risco.
