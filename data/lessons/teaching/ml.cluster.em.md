# Expectativa-maximização

## Atribuições latentes

A expectativa-maximização ajusta modelos com variáveis não observadas, como o componente que gerou cada ponto em uma mistura. O passo de esperança calcula a probabilidade a posteriori de cada atribuição dados os parâmetros atuais.

Para dois componentes igualmente ponderados com densidades p e q, a responsabilidade do primeiro componente é p dividido por p mais q. As responsabilidades de todos os componentes para um ponto somam um.

## O passo de maximização

O passo de maximização atualiza cada componente usando as responsabilidades como pesos suaves. As médias tornam-se médias ponderadas, e as covariâncias tornam-se produtos externos ponderados dos desvios.

Cada iteração completa não pode diminuir a verossimilhança dos dados observados. A garantia é de melhoria monótona, e não de um número fixo de iterações.

## Contagem de parâmetros

Uma mistura gaussiana com k componentes em d dimensões e covariâncias completas armazena k médias, k matrizes de covariância e k menos um pesos de mistura livres. Cada covariância completa contribui com d vezes d mais um dividido por dois entradas.

A parte da covariância, sozinha, portanto, tem k vezes d vezes d mais um dividido por dois parâmetros, o que cresce quadraticamente com a dimensão.
