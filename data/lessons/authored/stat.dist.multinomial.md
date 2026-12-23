# Distribuição multinomial

A distribuição multinomial generaliza a binomial de dois resultados para várias categorias. Um ensaio ainda tem um resultado, mas esse resultado agora cai em uma de \(k\) categorias com probabilidades \(p_1, p_2, \dots, p_k\) que somam um. Após \(n\) ensaios independentes, os dados são as contagens em cada categoria, e a distribuição descreve como essas contagens variam.

## Contagem de sequências

O número de sequências distintas com contagens \(n_1, n_2, \dots, n_k\) é o coeficiente multinomial

\[
\binom{n}{n_1, n_2, \dots, n_k} = \frac{n!}{n_1! n_2! \cdots n_k!}.
\]

O numerador conta todas as ordenações dos \(n\) ensaios. O denominador remove as ordenações dentro de cada categoria, porque duas sequências que diferem apenas pela troca de dois ensaios na mesma categoria são a mesma sequência de resultados.

Para três categorias com contagens 3, 2 e 1, o coeficiente é \(6!/(3!2!1!) = 60\). Esse número é o tamanho do espaço amostral quando apenas as contagens são registradas. Não é uma probabilidade, e pode ser muito maior que o número de ensaios.

O coeficiente também aparece na binomial como um caso especial. Fazendo \(k = 2\) e escrevendo \(n_1 = j\), \(n_2 = n-j\), recupera-se o conhecido \(\binom{n}{j}\).

## Contagens esperadas

Cada ensaio contribui com uma contagem para exatamente uma categoria, então a contagem \(N_i\) na categoria \(i\) tem esperança

\[
E[N_i] = n p_i.
\]

A linearidade da esperança não exige que as categorias sejam independentes, e também não exige que os ensaios sejam independentes. A contagem esperada é simplesmente o número de ensaios multiplicado pela probabilidade de cair naquela categoria.

Para um experimento multinomial com 200 ensaios e uma probabilidade de categoria de 0,35, a contagem esperada é \(200 \times 0,35 = 70\). A variância dessa contagem é \(n p_i (1-p_i)\), a mesma variância binomial, porque a questão de saber se um ensaio cai na categoria \(i\) é uma questão de Bernoulli.

As contagens esperadas são a ponte para o teste de aderência qui-quadrado. Esse teste compara a contagem observada em cada categoria com \(n p_i\), então a média multinomial é a quantidade em torno da qual esse teste é construído.

## A probabilidade multinomial

A probabilidade de um vetor de contagens específico é o coeficiente multiplicado pela probabilidade de uma sequência:

\[
P(N_1 = n_1, \dots, N_k = n_k) = \frac{n!}{n_1! \cdots n_k!} p_1^{n_1} \cdots p_k^{n_k}.
\]

Cada sequência com as contagens indicadas tem probabilidade \(p_1^{n_1} \cdots p_k^{n_k}\), e o coeficiente conta quantas dessas sequências existem. Quando as categorias são igualmente prováveis, cada sequência tem probabilidade \((1/k)^n\), então a probabilidade da contagem é o coeficiente dividido por \(k^n\).

Com três categorias igualmente prováveis e contagens 2, 1 e 0 em três ensaios, o coeficiente é \(3!/(2!1!0!) = 3\), e a probabilidade é \(3/27 = 1/9\). Manter a resposta como fração mostra o valor exato antes de qualquer aproximação decimal.
