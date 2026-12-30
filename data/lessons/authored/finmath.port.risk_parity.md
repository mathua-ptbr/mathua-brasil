# Diversificação, contribuição marginal de risco e paridade de risco

A paridade de risco aloca capital de modo que cada ativo contribua com uma parcela igual do risco total da carteira, em vez de uma parcela igual do capital. A construção usa as contribuições marginais de risco da decomposição de Euler da volatilidade da carteira e está intimamente relacionada ao índice de diversificação, que mede quanta redução de risco vem da correlação imperfeita.

## Paridade de risco e contribuições de risco: definição e hipóteses

Seja $w$ um vetor de pesos apenas comprados (long-only) com $w_i\ge 0$ e $\sum_i w_i=1$, e seja $\Sigma$ uma matriz de covariância positiva definida com volatilidade da carteira $\sigma_p=\sqrt{w^\top\Sigma w}>0$. A contribuição marginal de risco do ativo $i$ para a volatilidade é
$$MRC_i=\frac{\partial\sigma_p}{\partial w_i}=\frac{(\Sigma w)_i}{\sigma_p},$$
e sua contribuição total de risco é $RC_i=w_iMRC_i=w_i(\Sigma w)_i/\sigma_p$. O teorema de Euler para funções homogêneas fornece $\sum_i RC_i=\sigma_p$. A contribuição percentual para a variância é
$$RC_i^{(\%)}=\frac{w_i(\Sigma w)_i}{w^\top\Sigma w}\times 100,$$
e as contribuições percentuais somam cem entre os ativos. A paridade de risco exige $RC_i=RC_j$ para todos os pares, equivalentemente $w_i(\Sigma w)_i=w_j(\Sigma w)_j$. Para dois ativos não correlacionados, isso se reduz a $w_1\sigma_1=w_2\sigma_2$, resultando em $w_1=\sigma_2/(\sigma_1+\sigma_2)$. O índice de diversificação é
$$DR=\frac{\sum_i w_i\sigma_i}{\sigma_p}\ge 1,$$
com igualdade quando todos os ativos são perfeitamente correlacionados ou quando apenas um ativo é mantido. As fórmulas pressupõem variâncias finitas, volatilidade positiva e ausência de vendas a descoberto quando os pesos são restritos; a paridade de risco iguala o risco, não o retorno esperado.

## Paridade de risco e contribuições de risco: dedução e fórmulas centrais

A volatilidade da carteira $\sigma_p(w)=\sqrt{w^\top\Sigma w}$ é homogênea de grau um em $w$: $\sigma_p(tw)=t\sigma_p(w)$ para $t>0$. Derivando em relação a $t$ em $t=1$, obtém-se a identidade de Euler $\sum_i w_i\partial\sigma_p/\partial w_i=\sigma_p$. Calculando a derivada parcial, obtém-se $\partial\sigma_p/\partial w_i=(\Sigma w)_i/\sigma_p$, de modo que $w_i(\Sigma w)_i/\sigma_p$ soma $\sigma_p$. Elevando ao quadrado e normalizando por $\sigma_p^2$, obtêm-se as parcelas de variância que somam cem por cento. Para dois ativos não correlacionados, $\Sigma$ é diagonal, então $w_1^2\sigma_1^2=w_2^2\sigma_2^2$ em contribuições de risco iguais; tomando as raízes quadradas positivas, obtém-se $w_1\sigma_1=w_2\sigma_2$ e, com $w_1+w_2=1$, chega-se à forma fechada. O índice de diversificação satisfaz $DR\ge 1$ porque a matriz de covariância das exposições de peso unitário tem termos cruzados não negativos limitados por $\sigma_i\sigma_j$, e a igualdade vale quando a correlação é um em todos os pares.

## Paridade de risco e contribuições de risco: exemplo resolvido e casos-limite

Considere dois ativos não correlacionados com volatilidades de 20 por cento e 10 por cento. Contribuições de risco iguais exigem
$$w_1=\frac{\sigma_2}{\sigma_1+\sigma_2}=\frac{10}{20+10}=0,3333,$$
de modo que os pesos são 33,33 por cento e 66,67 por cento. A volatilidade da carteira é
$$\sigma_p=\sqrt{(0,3333\times 20)^2+(0,6667\times 10)^2}=9,43\text{ por cento},$$
e cada ativo contribui exatamente com 50 por cento da variância. A volatilidade média ponderada é $0,3333(20)+0,6667(10)=13,33$ por cento, então o índice de diversificação é $13,33/9,43=1,41$, que excede um porque a correlação é menor que um. No caso-limite em que ambas as volatilidades são iguais e a correlação é zero, a paridade de risco se reduz a pesos iguais de 50 por cento; com um único ativo, o índice de diversificação é exatamente um.

## Contraexemplo e armadilhas comuns

A afirmação de que a paridade de risco sempre maximiza o índice de Sharpe é falsa. Considere dois ativos não correlacionados com volatilidade igual de 20 por cento, retornos esperados de 12 por cento e 4 por cento, e taxa livre de risco de 2 por cento. A paridade de risco atribui 50 por cento a cada um, resultando em retorno esperado de 8 por cento, volatilidade $\sqrt{0,5^2 20^2+0,5^2 20^2}\approx 14,14$ por cento e índice de Sharpe $(8-2)/14,14\approx 0,42$. A carteira tangente coloca aproximadamente 83,3 por cento no ativo de maior retorno e 16,7 por cento no ativo de menor retorno, resultando em retorno esperado de cerca de 10,67 por cento, volatilidade de cerca de 16,97 por cento e índice de Sharpe de cerca de 0,51. Ambas as carteiras são apenas compradas e usam a mesma matriz de covariância, de modo que risco igual não implica recompensa máxima por unidade de risco total.

### Erro comum

Um erro comum é supor que pesos iguais equivalem à paridade de risco quando as volatilidades diferem; pesos iguais igualam o capital, não as contribuições de risco. Outro erro é calcular a contribuição marginal de risco apenas a partir da variância do ativo e ignorar os termos de covariância, o que só é válido quando todas as correlações são zero. Na fórmula da parcela de variância, os pesos devem ser mantidos como frações e a matriz de covariância deve ser positiva definida; se um ativo tiver volatilidade zero ou a volatilidade da carteira for zero, as contribuições de risco ficam indefinidas, e não iguais a zero.

## Conceitos relacionados

Esta aula se baseia na variância e covariância de carteiras e na decomposição de Euler de medidas de risco homogêneas. Ela se conecta a medidas de diversificação, à construção de carteiras por orçamento de risco e ao contraste entre carteiras de paridade de risco e carteiras tangentes de média-variância.
