# A Família Exponencial

**Família exponencial:** uma família de distribuições cuja função de probabilidade ou densidade pode ser escrita como $h(x) \exp(\eta(\theta) T(x) - A(\theta))$, com $h$ um fator que depende apenas de $x$, $T$ a estatística suficiente, $\eta$ o parâmetro natural e $A$ a função log-partição.

## A forma canônica

A forma separa a densidade em um fator que depende apenas dos dados e uma exponencial cujo argumento é linear em uma estatística e um parâmetro. A estatística $T(x)$ resume os dados, o parâmetro natural $\eta(\theta)$ a multiplica, e a função log-partição $A(\theta)$ é a constante que faz a integral sobre o suporte ser igual a um. Qualquer família com essa forma compartilha a mesma maquinaria.

## Resolvido: lendo uma Bernoulli

Uma variável de Bernoulli com probabilidade de sucesso $p$ tem função de probabilidade $p^x (1-p)^{1-x}$ nos valores zero e um. Fatorando-a, obtém-se $(1-p)\exp(x \log(p/(1-p)))$, de modo que a estatística suficiente é $x$, o parâmetro natural é o logaritmo das chances e a função log-partição é $-\log(1-p)$. Ler essas três peças de uma função de probabilidade familiar é o exercício padrão.

## Membros e não membros

As famílias de Poisson, binomial, exponencial, normal, gama e beta todas pertencem, porque cada uma pode ser colocada na forma canônica. A de Cauchy não pertence, porque seu termo logarítmico não se separa em uma estatística multiplicada por um parâmetro. Uma uniforme cujo suporte depende do parâmetro, ou uma mistura de duas distribuições, em geral também não pertence, e a fronteira está exatamente onde a fatoração falha.
