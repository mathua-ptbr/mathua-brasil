# Distribuições marginais

**Distribuição marginal:** a distribuição de uma variável de um par, obtida somando a função de probabilidade conjunta sobre todos os valores da outra variável, ou integrando a densidade conjunta em relação a ela.

## Somando uma variável

Para um par discreto, a marginal de $X$ é $p_X(x) = \sum_y p(x, y)$, e a marginal de $Y$ é a soma simétrica. No caso contínuo, a soma se torna uma integral em relação à outra coordenada. A operação simplesmente esquece a segunda variável, colapsando uma tabela sobre uma de suas margens, e o que resta é uma distribuição genuína de uma única variável.

## Resolvido: uma tabela conjunta

Uma função de probabilidade conjunta sobre os quatro pares de zero a um é proporcional aos pesos um, dois, três e quatro. Os pesos somam dez, e os pares com $X = 1$ carregam os dois últimos pesos, então a probabilidade marginal de que $X$ seja um é $(3 + 4)/10 = 0,7$. Somar uma coluna da tabela é todo o cálculo.

## As marginais não determinam a conjunta

Duas distribuições conjuntas diferentes podem compartilhar o mesmo par de marginais, então as margens sozinhas não descrevem a dependência. Por exemplo, uma lei conjunta concentrada na diagonal e uma lei independente com as mesmas margens têm ambas essas margens, mas atribuem massas bem diferentes às células fora da diagonal. A lei conjunta carrega estritamente mais informação do que as duas margens juntas.
