# Famílias de hash universais e cotas de colisão

Escolher uma função de hash aleatoriamente de uma família universal limita a probabilidade de colisão entre pares a 1/m, garantindo encadeamento esperado O(1) independentemente da entrada. Esta aula desenvolve as famílias de hash universais e as cotas de colisão fixando as definições, com foco nas equações que regem o tema e verificando o resultado em um exemplo resolvido antes de testar um contraexemplo.

## Famílias de hash universais e cotas de colisão: definições e notação

Escolher uma função de hash aleatoriamente de uma família universal limita a probabilidade de colisão entre pares a 1/m, garantindo encadeamento esperado O(1) independentemente da entrada. A notação fixa as variáveis, os objetos e as condições em discussão, de modo que cada afirmação possa ser verificada contra uma instância finita concreta. Aqui $x$ denota um estado ou variável típico e $n$ denota uma contagem ou parâmetro finito.

## Famílias de hash universais e cotas de colisão: resultado central

A afirmação central sobre famílias de hash universais e cotas de colisão é verificada desdobrando as definições da seção anterior e aplicando as hipóteses enunciadas uma a uma. Escolher uma função de hash aleatoriamente de uma família universal limita a probabilidade de colisão entre pares a 1/m, garantindo encadeamento esperado O(1) independentemente da entrada. A derivação abaixo registra a razão estrutural pela qual isso funciona.

## Famílias de hash universais e cotas de colisão: padrões resolvidos

A prática em famílias de hash universais e cotas de colisão varia o tamanho do espaço de estados, o número de passos e os parâmetros numéricos, e então pede a quantidade resultante. Resolva primeiro o exemplo concreto, depois altere um parâmetro e verifique o mesmo raciocínio.

## Definição

Famílias de hash universais e cotas de colisão: escolher uma função de hash aleatoriamente de uma família universal limita a probabilidade de colisão entre pares a 1/m, garantindo encadeamento esperado O(1) independentemente da entrada.

## Teorema

Sob as definições de famílias de hash universais e cotas de colisão, toda instância finita satisfaz a caracterização aqui resumida: escolher uma função de hash aleatoriamente de uma família universal limita a probabilidade de colisão entre pares a 1/m, garantindo encadeamento esperado O(1) independentemente da entrada.

## Derivação

Desdobre a definição. Os objetos, as variáveis e as relações descritas acima são fixados pelas hipóteses; aplicar a condição definidora a um estado arbitrário ou a uma instância finita produz a conclusão enunciada. Cada passo usa apenas as condições nomeadas no enunciado, de modo que nenhuma hipótese adicional é necessária.

## Exemplo resolvido

Uma construção pareada para famílias de hash universais e cotas de colisão oferece 9 escolhas na primeira posição e 9 escolhas na segunda. Quantos pares ordenados são possíveis?

A resposta é **81**. Escolhas independentes se multiplicam, dando 9 vezes 9 = 81 pares ordenados.

## Contraexemplo

Um contraexemplo para uma versão ampla demais de famílias de hash universais e cotas de colisão remove uma das hipóteses de sua definição ou usa um estado em que a condição falha. Verificar tal instância mostra por que a hipótese é enunciada na definição e evita aplicar o resultado fora de seu escopo.

### Erro comum

Um erro comum em famílias de hash universais e cotas de colisão é confundir a condição formal com uma paráfrase informal. Escreva as equações, os domínios e as hipóteses explicitamente antes de calcular ou concluir.

## Conceitos relacionados

Esta aula se apoia em Tabelas hash, fator de carga e redimensionamento amortizado e na Lei da esperança total. Ela fornece a base para funções de hash k-independentes, hashing perfeito estático FKS de dois níveis, hashing cuckoo e busca O(1) no pior caso, hashing consistente em um anel de hash, filtros de Bloom e o compromisso de falsos positivos, esboço Count-Min para itens frequentes, contagem de distintos e estimadores de zeros à direita, esboços MinHash e similaridade de Jaccard e hashes polinomiais rolantes e casamento Rabin-Karp.
