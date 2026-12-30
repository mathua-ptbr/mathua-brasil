# Equivalentes de certeza e escolha de carteira

Um equivalente de certeza converte um pagamento arriscado no valor livre de risco que proporciona a mesma utilidade esperada. A diferença entre o valor esperado e o equivalente de certeza é o prêmio de risco, de modo que o equivalente de certeza fornece uma escala única em reais ou em porcentagem para comparar perspectivas arriscadas entre diferentes funções de utilidade.

## Equivalentes de certeza e escolha de carteira: definição e hipóteses

Seja $W$ um pagamento aleatório e $U$ uma função de utilidade estritamente crescente em um intervalo de valores de riqueza. O equivalente de certeza $CE$ é o único valor que satisfaz
$$U(CE)=E[U(W)].$$
Como $U$ é estritamente crescente, sua inversa existe na imagem de $U$ e $CE=U^{-1}(E[U(W)])$. O prêmio de risco é $\pi=E[W]-CE$. Para a utilidade logarítmica e uma aposta com dois resultados pagando $w_1$ com probabilidade $p$ e $w_2$ com probabilidade $1-p$, com $w_1,w_2>0$,
$$CE=w_1^p w_2^{1-p}.$$
Para preferências média-variância com retorno esperado $\mu$, volatilidade $\sigma$ e aversão ao risco $A>0$, o equivalente de certeza em unidades de retorno é $CE=\mu-\frac{1}{2}A\sigma^2$. A fórmula logarítmica exige resultados positivos, enquanto a fórmula média-variância pode ficar abaixo da taxa livre de risco ou tornar-se negativa quando a penalidade da variância é grande, o que sinaliza que a aproximação quadrática está sendo usada fora de um intervalo razoável de riqueza. Para um pagamento determinístico $W=w$, toda fórmula fornece $CE=w$ e $\pi=0$.

## Equivalentes de certeza e escolha de carteira: dedução e fórmulas principais

Para dois resultados sob utilidade logarítmica, $E[\ln W]=p\ln w_1+(1-p)\ln w_2$. Exponenciar ambos os lados usa o fato de que a inversa de $\ln$ é $\exp$, o que fornece $CE=e^{p\ln w_1+(1-p)\ln w_2}=w_1^p w_2^{1-p}$. Para a utilidade média-variância $U(\mu,\sigma)=\mu-\frac{1}{2}A\sigma^2$, o equivalente de certeza é lido diretamente como a utilidade em unidades de retorno, pois a utilidade já está expressa como um retorno equivalente de certeza. Em geral, a desigualdade de Jensen para $U$ côncava fornece $E[U(W)]\le U(E[W])$, de modo que aplicar a inversa crescente resulta em $CE\le E[W]$ e $\pi\ge 0$ para todo investidor avesso ao risco e toda aposta não degenerada.

## Equivalentes de certeza e escolha de carteira: exemplo resolvido e casos-limite

Considere a aposta justa que paga 150 reais ou 50 reais com probabilidade 0,5 cada. Seu valor esperado é 100 reais e seu equivalente de certeza sob utilidade logarítmica é
$$CE=150^{0.5}50^{0.5}=\sqrt{7500}=86{,}60\text{ reais}.$$
O prêmio de risco é $100-86{,}60=13{,}40$ reais. Para um investidor média-variância com retorno esperado de 10 por cento, volatilidade de 20 por cento e aversão ao risco $A=3$,
$$CE=10-\frac{1}{2}(3)(0{,}20)^2\times 100=10-6=4{,}00\text{ por cento}.$$
A penalidade de risco é de 6 pontos percentuais, o que deixa um equivalente de certeza positivo. No limite de um resultado determinístico, com $w_1=w_2=100$, a fórmula logarítmica retorna 100 e o prêmio de risco é zero; quando $A\to 0$, o equivalente de certeza média-variância tende ao retorno esperado.

## Contraexemplo e erros comuns

A afirmação de que um valor esperado maior sempre implica um equivalente de certeza maior para todo investidor avesso ao risco é falsa. Compare 100 reais certos com uma aposta que paga 10 reais ou 210 reais com probabilidades iguais. A aposta tem valor esperado de 110 reais, que é maior, mas seu equivalente de certeza sob utilidade logarítmica é $\sqrt{10\times 210}=45{,}83$ reais, muito abaixo dos 100 certos. Ambas as opções são positivas e a utilidade logarítmica é estritamente côncava, de modo que o exemplo satisfaz a definição de equivalente de certeza e mostra que o risco pode dominar uma média mais alta.

### Erro comum

Um erro comum é reportar o valor esperado como o equivalente de certeza, o que zera o prêmio de risco e ignora a aversão ao risco. Outro erro é calcular a média dos resultados com pesos iguais quando as probabilidades são diferentes, ou aplicar o equivalente de certeza logarítmico a uma aposta com resultado zero ou negativo, onde o logaritmo não está definido. Equivalentes de certeza média-variância também devem usar a variância nas mesmas unidades da média: uma volatilidade cotada em porcentagem deve ser dividida por cem antes de ser elevada ao quadrado, caso contrário a penalidade fica errada por um fator de dez mil.

## Conceitos relacionados

Esta aula aplica a utilidade esperada e a aversão ao risco de Arrow-Pratt e baseia-se no retorno esperado e na variância de carteiras. Ela conduz à escolha de carteira média-variância, ao critério de Kelly e à avaliação ajustada ao risco de projetos incertos e decisões de seguro.
