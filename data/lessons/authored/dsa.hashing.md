# Tabelas hash, fator de carga e redimensionamento amortizado

Objetivo: raciocinar sobre os custos esperados e de pior caso de uma tabela hash, calcular fatores de carga e distinguir tempo esperado de tempo amortizado. O hashing troca a ordem por acesso direto e é o principal exemplo em que a distribuição da entrada entra em uma afirmação de complexidade.

## Fator de carga

Uma tabela hash com \(m\) baldes contendo \(n\) chaves tem fator de carga \(\alpha = n/m\). No encadeamento separado, uma busca malsucedida examina toda a cadeia no balde indicado pelo hash, que tem comprimento esperado \(\alpha\) quando o hash é uniforme. Uma busca bem-sucedida examina cerca de \(1+\alpha/2\) nós. Com endereçamento aberto e sondagem linear, o número esperado de sondagens cresce acentuadamente à medida que \(\alpha\) se aproxima de um: uma busca malsucedida precisa de cerca de \(\tfrac12(1+1/(1-\alpha)^2)\) sondagens e uma busca bem-sucedida de cerca de \(\tfrac12(1+1/(1-\alpha))\). A aproximação de hashing uniforme \(1/(1-\alpha)\) é um modelo diferente e subestima a sondagem linear em carga alta. O fator de carga deve permanecer limitado longe de um para que essas aproximações sejam úteis.

## Colisões e encadeamento

Uma colisão ocorre quando duas chaves distintas recebem o mesmo balde pelo hash. O encadeamento armazena uma lista por balde, de modo que as colisões custam comparações extras, mas nunca enchem a tabela. O hashing uniforme é uma suposição sobre a função de hash, não um teorema sobre chaves arbitrárias. Uma função de hash ruim pode enviar todas as chaves para um único balde, o que torna a busca \(\Theta(n)\) no pior caso. O limite esperado é sobre a função de hash ou sobre uma entrada aleatória, e não diz nada sobre um conjunto de chaves adversário específico.

## Redimensionamento e custo amortizado

Quando o fator de carga ultrapassa um limiar, aloca-se uma tabela maior e reinsere-se cada chave. Se a capacidade dobra, o número total de reinserções ao longo de \(n\) inserções a partir de uma tabela vazia é \(n-1\) para \(n\) uma potência de dois. O custo amortizado por inserção é, portanto, constante, ainda que a única inserção que dispara um redimensionamento custe \(\Theta(n)\). Esta é uma afirmação amortizada sobre uma sequência e não requer uma distribuição sobre as chaves. Também é separada da afirmação esperada sobre as contagens de sondagens.

O estudante deve ser capaz de calcular um fator de carga, comparar o encadeamento com o endereçamento aberto e dizer se um limite declarado é de pior caso, esperado ou amortizado.

## Definição

Uma tabela hash armazena chaves em \(m\) baldes por meio de uma função de hash \(h\) que mapeia cada chave para um índice. O fator de carga é \(\alpha = n/m\), o número médio de chaves por balde. As colisões são resolvidas por encadeamento, que mantém uma lista por balde, ou por endereçamento aberto, que sonda outras posições.

## Exemplo resolvido

Sejam \(m = 10\) e \(h(k) = k \bmod 10\), e insiram-se 12, 22, 32, 45, 55, 67, 78. Os índices dos baldes são 2, 2, 2, 5, 5, 7, 8. Com encadeamento, o balde de índice 2 contém três chaves, o balde de índice 5 contém duas, e os baldes de índices 7 e 8 contêm uma cada. O fator de carga é \(7/10 = 0,7\). Uma busca bem-sucedida por 32 percorre a cadeia no índice 2, e uma busca malsucedida por 43 percorre a mesma cadeia e então para, de modo que seu custo depende do comprimento da cadeia e não de \(n\) diretamente.

## Dedução

Sob hashing uniforme simples, cada chave tem a mesma probabilidade de cair em qualquer balde, independentemente das outras. O número esperado de chaves em um dado balde é, portanto, \(n/m = \alpha\). Uma busca malsucedida examina toda essa cadeia, de modo que seu custo esperado é \(\Theta(1 + \alpha)\): a constante cobre o cálculo do hash e o início da lista, e o \(\alpha\) cobre a cadeia.

Uma busca bem-sucedida examina, em média, cerca de metade de sua cadeia mais a própria chave, o que dá \(\Theta(1 + \alpha/2)\). Quando \(\alpha\) é limitado por uma constante, as operações são de tempo constante em média. Uma tabela que cresce quando \(\alpha\) ultrapassa um limiar fixo mantém esse limite: dobrar a capacidade e refazer o hash de \(n\) chaves custa \(O(n)\), e distribuir esse custo pelas inserções desde o último redimensionamento dá \(O(1)\) amortizado.

### Erro comum

O limite de caso médio não é um limite de pior caso. Se toda chave recebe o mesmo balde pelo hash, toda operação percorre uma cadeia de comprimento \(n\), e nenhuma quantidade de média sobre as chaves conserta um conjunto adversário. O hashing universal, que escolhe a função aleatoriamente de uma família, é o que faz o argumento de média se aplicar a qualquer entrada fixa.

## Conceitos relacionados

Esta aula se baseia em Modelos de custo e notação assintótica, As regras do produto e da soma para contagem e Vetores, laços e invariantes de laço e as aplica a Tabelas hash, fator de carga e redimensionamento amortizado.
