# Otimização média-variância de Markowitz

A escolha de carteira de Markowitz equilibra o retorno esperado com a variância. Um investidor ou minimiza a variância para um retorno esperado exigido, ou maximiza o retorno esperado menos uma penalidade de aversão ao risco. Para dois ativos, o peso de variância mínima tem forma fechada e, para um ativo de risco mais um ativo livre de risco, o peso ótimo no ativo de risco é proporcional ao índice de Sharpe.

## Otimização média-variância de Markowitz: definição e hipóteses

Seja $\Sigma$ a matriz de covariância positiva definida de $n$ ativos de risco, $\mu$ o vetor de retornos esperados e $w$ os pesos da carteira com $w^\top\mathbf{1}=1$. O problema média-variância minimiza $\frac{1}{2}w^\top\Sigma w$ sujeito a $w^\top\mu=R$ e $w^\top\mathbf{1}=1$, ou, de forma equivalente, maximiza $w^\top\mu-\frac{1}{2}A w^\top\Sigma w$ com aversão ao risco $A>0$ quando não há restrição de retorno. Para dois ativos de risco com volatilidades $\sigma_1,\sigma_2>0$ e correlação $\rho$, o peso de variância mínima global no ativo 1 é
$$w_1^*=\frac{\sigma_2^2-\rho\sigma_1\sigma_2}{\sigma_1^2+\sigma_2^2-2\rho\sigma_1\sigma_2}.$$
Com um ativo de risco, taxa livre de risco $r_f$ e aversão ao risco $A>0$, a fração ótima no ativo de risco é $w^*=(\mu-r_f)/(A\sigma^2)$. Restrições de posição comprada adicionam $w_i\ge 0$; sem elas, os pesos podem exceder um ou tornar-se negativos, o que corresponde a posições vendidas ou empréstimos.

## Otimização média-variância de Markowitz: dedução e fórmulas centrais

Para deduzir o peso com um ativo de risco, maximize $f(w)=r_f+w(\mu-r_f)-\frac{1}{2}A w^2\sigma^2$. A condição de primeira ordem é $f'(w)=\mu-r_f-Aw\sigma^2=0$, logo $w^*=(\mu-r_f)/(A\sigma^2)$; a segunda derivada é $-A\sigma^2<0$, o que confirma um máximo. Para dois ativos com $w_2=1-w_1$, derive a variância quadrática $\sigma_p^2(w_1)$ em relação a $w_1$ e iguale a derivada a zero. Resolvendo a equação linear, obtém-se o $w_1^*$ indicado. Na forma matricial, o ótimo sem restrições com um ativo livre de risco é a carteira tangente proporcional a $\Sigma^{-1}(\mu-r_f\mathbf{1})$, escalada por $1/A$ quando a alavancagem é irrestrita.

## Otimização média-variância de Markowitz: exemplo resolvido e casos-limite

Considere dois ativos de risco com volatilidades de 20 por cento e 30 por cento e correlação zero. O peso de variância mínima no ativo 1 é
$$w_1^*=\frac{30^2}{20^2+30^2}=\frac{900}{1300}=0,6923,$$
de modo que a carteira mantém 69,23 por cento no ativo 1 e 30,77 por cento no ativo 2. Sua volatilidade é
$$\sigma_{\min}=\sqrt{(0,6923\times 20)^2+(0,3077\times 30)^2}=16,64\text{ por cento}.$$
Para comparação, a carteira de pesos iguais tem volatilidade $\sqrt{0,25(400)+0,25(900)}=18,03$ por cento, logo a carteira de variância mínima é mais segura. Como caso-limite, quando os dois ativos têm volatilidade igual, o peso de variância mínima é 50 por cento quando a correlação é zero e, se a correlação for um, a variância quadrática torna-se linear e toda carteira tem a mesma volatilidade, dada pela média ponderada.

## Contraexemplo e armadilhas comuns

A afirmação de que pesos iguais sempre minimizam a variância é falsa quando as volatilidades diferem. Com volatilidades de 10 por cento e 30 por cento e correlação zero, pesos iguais dão $\sigma_p=\sqrt{0,25(100)+0,25(900)}\approx 15,81$ por cento, enquanto o peso de variância mínima $w_1^*=30^2/(10^2+30^2)=0,90$ dá $\sigma_p=\sqrt{0,81(100)+0,01(900)}=\sqrt{90}\approx 9,49$ por cento. Ambas as carteiras são viáveis e de posição comprada, portanto a ponderação igual não é ótima.

### Erro comum

Um erro comum é escolher a carteira com o maior retorno esperado e ignorar a variância, o que só é ótimo para investidores neutros ao risco com $A=0$. Outro erro é minimizar a variância para um retorno-alvo sem impor que esse retorno-alvo esteja no intervalo viável, ou esquecer que os pesos de variância mínima sem restrições podem exceder um ou tornar-se negativos. A aversão ao risco $A$ também deve ser compatível com as unidades de retornos e variância ao calcular $w^*=(\mu-r_f)/(A\sigma^2)$.

## Conceitos relacionados

Esta aula baseia-se em retorno esperado, variância e covariância de carteiras e em otimização quadrática. Ela conduz à fronteira eficiente, à separação em dois fundos, ao modelo de precificação de ativos de capital e a alternativas de paridade de risco que substituem a utilidade média-variância por contribuições iguais de risco.
