# A Função de Probabilidade

**Função de probabilidade:** Para uma variável aleatória discreta, a função de probabilidade é $p(x) = P(X = x)$. As probabilidades são não negativas e somam um sobre os valores da variável.

## As probabilidades somam um

Os valores de uma variável aleatória discreta formam um conjunto enumerável, e os eventos de que a variável é igual a cada valor são disjuntos. A aditividade enumerável faz com que suas probabilidades somem a probabilidade de todo o espaço, que é um. Uma lista de números é uma função de probabilidade válida exatamente quando é não negativa e seu total é um, e normalizar qualquer lista de pesos positivos produz uma função desse tipo.

## Resolvido: normalizando pesos

Uma variável aleatória assume quatro resultados com pesos dois, quatro, seis e oito. O total é vinte, então a probabilidade do último resultado é $8/20 = 0,4$. Cada peso dividido pelo total dá uma probabilidade, e as quatro probabilidades agora somam um. Normalizar pelo total é a receita geral para transformar contagens ou pesos em uma função de probabilidade.

## Das probabilidades à função de distribuição

A função de distribuição de uma variável discreta é o total acumulado das probabilidades: $F(x)$ é a soma de $p(v)$ sobre todos os valores $v$ menores ou iguais a $x$. Ela é constante entre os valores e salta exatamente uma probabilidade em cada valor, de modo que a função de probabilidade é recuperável a partir dos saltos. É por isso que uma distribuição discreta pode ser descrita por qualquer um dos dois objetos, e cada um é construído a partir do outro.
