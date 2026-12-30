# Integração por partes

**Integração por partes:** a regra do produto lida de trás para frente transforma a integral de um produto em um termo de fronteira menos outra integral, trocando um produto por algo mais simples.

## A regra e sua origem

Integrando ambos os lados da regra do produto, obtém-se a fórmula de integração por partes: a integral de u vezes a derivada de v é igual ao produto de u por v menos a integral de v vezes a derivada de u, tudo entendido em um intervalo definido, com o produto avaliado nos extremos. O objetivo é transferir a derivada de um fator para o outro. Escolher qual fator derivar é toda a arte, e o guia usual é derivar o fator que se simplifica, como um polinômio, e integrar o fator que permanece simples.

## Resolvido: um polinômio vezes uma exponencial

Para o integrando que multiplica a entrada pela exponencial, derivar a entrada a transforma em uma constante e integrar a exponencial a deixa essencialmente inalterada. Aplicando a fórmula, obtém-se um termo de fronteira igual ao produto avaliado nos extremos menos a integral da exponencial sozinha. A integral restante é elementar, de modo que todo o cálculo se reduz a uma avaliação de fronteira e a uma primitiva fácil, e é por isso que esse integrando é o primeiro exemplo padrão da técnica.

## Uso repetido e tabular

Quando o fator que está sendo derivado é um polinômio de grau mais alto, a regra é aplicada repetidamente até que a derivada se torne zero, e os termos de fronteira se acumulam. Organizar as repetições em uma tabela, derivando em uma coluna e integrando na outra, mantém o controle dos sinais alternados e do grau decrescente. A mesma fórmula é a origem das fórmulas de redução para potências de funções trigonométricas e logarítmicas, em que cada aplicação diminui um expoente em uma unidade, em vez de eliminar um fator de imediato.
