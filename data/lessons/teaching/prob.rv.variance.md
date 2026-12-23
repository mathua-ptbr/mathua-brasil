# Variância pelo Segundo Momento

**Variância:** $\operatorname{Var}(X) = E[(X - \mu)^2] = E[X^2] - \mu^2$, em que $\mu = E[X]$.

## Dispersão em torno da média

A variância calcula a média das distâncias ao quadrado em relação à média, de modo que mede a dispersão, e não a posição. Expandir o quadrado e usar a linearidade fornece a forma de cálculo $E[X^2] - \mu^2$, que precisa apenas dos dois primeiros momentos e evita subtrair de cada valor. Elevar ao quadrado faz com que grandes desvios contem de forma desproporcional e impede que os dois lados se cancelem.

## Exemplo resolvido: uma função de probabilidade com três pontos

Uma variável assume zero, um e dois com probabilidades de um quarto, um meio e um quarto. A média é um, e o segundo momento é $0 + 0,5 + 1 = 1,5$, logo a variância é $1,5 - 1 = 0,5$. Os mesmos números a partir da definição dão $0,25(1)^2 + 0,5(0)^2 + 0,25(1)^2 = 0,5$, o que confirma que as duas formas coincidem.

## Escala e unidades

A variância está em unidades ao quadrado da variável, então sua raiz quadrada, o desvio padrão, é a grandeza a ser comparada com os próprios valores. Deslocar uma variável não altera sua variância, enquanto multiplicá-la por uma constante multiplica a variância pelo quadrado dessa constante. Essas duas regras resumem todo o efeito de uma transformação linear sobre a dispersão.
