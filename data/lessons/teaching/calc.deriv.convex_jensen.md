# Convexidade e a Desigualdade de Jensen

**Função convexa:** uma função cujo gráfico fica abaixo de toda corda entre dois de seus pontos; de forma equivalente, uma função com derivada segunda não negativa, e que satisfaz a desigualdade de Jensen.

## Duas faces da convexidade

Uma função é convexa quando a corda reta que une dois pontos quaisquer de seu gráfico fica acima do gráfico entre eles. Para uma função duas vezes diferenciável, isso equivale a ter derivada segunda não negativa em todo o intervalo, de modo que a inclinação nunca diminui. A convexidade é preservada pela adição e pela multiplicação por uma constante positiva, e a soma de uma função convexa com uma função linear é convexa. As duas descrições, geométrica e analítica, são usadas de forma intercambiável, e cada uma é mais conveniente em problemas diferentes.

## A desigualdade de Jensen

A desigualdade de Jensen generaliza a condição da corda para mais de dois pontos: para uma função convexa e pesos que somam um, o valor na média ponderada é no máximo a média ponderada dos valores. Para dois pontos com pesos iguais a um meio cada, isso é exatamente o ponto médio da corda situado acima do gráfico. A desigualdade se inverte para funções côncavas, e a igualdade vale apenas onde a função é linear. É a ferramenta padrão para provar desigualdades sobre médias e para limitar esperanças de funções convexas.

## Subgradientes e aplicações

Uma função convexa em um intervalo aberto é contínua, mas não precisa ser diferenciável em todos os pontos, como mostra o valor absoluto em zero; onde ela é diferenciável, a derivada é crescente. Essa derivada monótona é o que torna a otimização convexa tratável, pois uma derivada nula, onde ela existe, é um mínimo global. A desigualdade de Jensen e a convexidade, juntas, explicam por que calcular a média de um custo convexo é mais barato do que calcular o custo da média, que é a intuição por trás de muitos resultados de risco e otimização.
