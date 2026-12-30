# Retorno esperado, variância e covariância de carteiras

Uma carteira combina ativos em um único retorno aleatório. Seu retorno esperado é a média ponderada dos retornos esperados dos ativos, enquanto sua variância depende das variâncias individuais e das covariâncias entre os ativos. A covariância é o canal pelo qual a diversificação reduz o risco abaixo de uma simples média ponderada das volatilidades.

## Retorno e risco da carteira: definição e hipóteses

Sejam $n\ge 1$ ativos com retornos esperados $\mu_i$ e pesos $w_i$ satisfazendo $\sum_{i=1}^{n}w_i=1$. O retorno da carteira é $R_p=\sum_i w_i R_i$, de modo que seu retorno esperado é
$$E[R_p]=\sum_{i=1}^{n}w_i\mu_i.$$
Para dois ativos com desvios padrão $\sigma_1,\sigma_2>0$ e correlação $\rho\in[-1,1]$, a covariância é $\operatorname{Cov}(R_1,R_2)=\rho\sigma_1\sigma_2$ e a variância da carteira é
$$\sigma_p^2=w_1^2\sigma_1^2+w_2^2\sigma_2^2+2w_1w_2\rho\sigma_1\sigma_2.$$
De modo mais geral, $\sigma_p^2=w^\top\Sigma w$, em que $\Sigma$ é a matriz de covariância. As fórmulas exigem segundos momentos finitos e pesos constantes ao longo do período de medição. Em $\rho=1$, a volatilidade da carteira é a média ponderada $w_1\sigma_1+w_2\sigma_2$; em $\rho=-1$, ela pode se anular para os pesos adequados; em $\rho=0$, o termo cruzado desaparece.

## Retorno e risco da carteira: dedução e fórmulas centrais

A esperança é linear, logo $E[\sum w_iR_i]=\sum w_iE[R_i]$ sem nenhuma hipótese de independência. Para a variância, escreva $R_p-E[R_p]=\sum_i w_i(R_i-\mu_i)$ e eleve ao quadrado:
$$\operatorname{Var}(R_p)=\sum_i\sum_j w_iw_j\operatorname{Cov}(R_i,R_j).$$
Agrupando os termos diagonais $w_i^2\sigma_i^2$ e duas vezes cada covariância fora da diagonal, obtém-se a fórmula para dois ativos. O fator dois aparece porque tanto o termo $(1,2)$ quanto o $(2,1)$ contribuem com $w_1w_2\operatorname{Cov}(R_1,R_2)$. A covariância escala como $\operatorname{Cov}(R_1,R_2)=\rho\sigma_1\sigma_2$, o que faz da correlação o ingrediente adimensional que determina quanto o termo cruzado compensa as variâncias individuais.

## Retorno e risco da carteira: exemplo resolvido e casos-limite

Suponha que o ativo 1 tenha retorno esperado de 8 por cento e volatilidade de 20 por cento, e que o ativo 2 tenha retorno esperado de 4 por cento e volatilidade de 10 por cento, com correlação de 25 por cento. Com 60 por cento no ativo 1 e 40 por cento no ativo 2,
$$E[R_p]=0,6(8)+0,4(4)=6,40\text{ por cento}.$$
Em unidades decimais, $\sigma_p^2=0,36(0,04)+0,16(0,01)+2(0,6)(0,4)(0,25)(0,2)(0,1)=0,02$, logo $\sigma_p=\sqrt{0,02}=13,56$ por cento. A covariância em unidades de porcento ao quadrado é $\rho\sigma_1\sigma_2=0,25\times 20\times 10=50,00$ por cento ao quadrado. Se a correlação fosse 100 por cento, o termo cruzado aumentaria e a volatilidade da carteira seria igual a $0,6(20)+0,4(10)=16$ por cento, a média ponderada das volatilidades.

## Contraexemplo e armadilhas comuns

A afirmação de que acrescentar um segundo ativo sempre torna uma carteira mais segura do que seu ativo mais seguro é falsa quando a correlação é alta. Tome pesos de 50 por cento cada, volatilidades de 20 por cento e 30 por cento e correlação de 100 por cento. A volatilidade da carteira é $0,5(20)+0,5(30)=25$ por cento, que é maior do que a volatilidade de 20 por cento do ativo 1 isolado. A fórmula da variância para dois ativos se aplica com $\rho=1$ e confirma que a diversificação reduz o risco em relação à média ponderada, mas não necessariamente abaixo de cada componente individual.

### Erro comum

Um erro comum é calcular a variância da carteira como $w_1^2\sigma_1^2+w_2^2\sigma_2^2$ ignorando o termo de covariância, o que só é correto quando a correlação é zero. Outro erro é usar a correlação diretamente no lugar da covariância na fórmula da variância, ou esquecer o fator dois no termo cruzado. Os pesos também devem ser mantidos na forma decimal, e não em porcentagem, ao elevar a variância ao quadrado.

## Conceitos relacionados

Esta aula se apoia na variância e na covariância univariadas e na multiplicação de matrizes para formas quadráticas. Ela conduz à otimização de média-variância de Markowitz, à fronteira eficiente, ao modelo de precificação de ativos de capital e à decomposição de risco por paridade de risco.
