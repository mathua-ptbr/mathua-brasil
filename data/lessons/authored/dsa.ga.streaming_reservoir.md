# Algoritmos de streaming: reservoir e Misra-Gries

A amostragem por reservatório (reservoir sampling) extrai uma amostra uniforme de k itens em uma única passagem com memória O(k), e o Misra-Gries rastreia heavy hitters determinísticos em O(1/epsilon) contadores. Esta aula desenvolve Algoritmos de streaming: reservoir e Misra-Gries fixando as definições, com foco nas equações que regem o problema e verificando o resultado em um exemplo resolvido antes de testar um contraexemplo.

## Algoritmos de streaming: reservoir e Misra-Gries: definições e notação

A amostragem por reservatório (reservoir sampling) extrai uma amostra uniforme de k itens em uma única passagem com memória O(k), e o Misra-Gries rastreia heavy hitters determinísticos em O(1/epsilon) contadores. A notação fixa as variáveis, os objetos e as condições em discussão, de modo que cada afirmação possa ser verificada em uma instância finita concreta. Aqui $x$ denota um estado ou variável típico e $n$ denota uma contagem ou parâmetro finito.

## Algoritmos de streaming: reservoir e Misra-Gries: resultado central

A afirmação central para Algoritmos de streaming: reservoir e Misra-Gries é verificada desdobrando as definições da seção anterior e aplicando as hipóteses enunciadas uma a uma. A amostragem por reservatório (reservoir sampling) extrai uma amostra uniforme de k itens em uma única passagem com memória O(k), e o Misra-Gries rastreia heavy hitters determinísticos em O(1/epsilon) contadores. A derivação abaixo registra a razão estrutural pela qual isso funciona.

## Algoritmos de streaming: reservoir e Misra-Gries: padrões resolvidos

A prática para Algoritmos de streaming: reservoir e Misra-Gries varia o tamanho do espaço de estados, o número de passos e os parâmetros numéricos, e então pede a quantidade resultante. Resolva primeiro o exemplo concreto, depois altere um parâmetro e verifique o mesmo raciocínio.

## Definição

Algoritmos de streaming: reservoir e Misra-Gries: A amostragem por reservatório (reservoir sampling) extrai uma amostra uniforme de k itens em uma única passagem com memória O(k), e o Misra-Gries rastreia heavy hitters determinísticos em O(1/epsilon) contadores.

## Teorema

Sob as definições de Algoritmos de streaming: reservoir e Misra-Gries, toda instância finita satisfaz a caracterização aqui resumida: A amostragem por reservatório (reservoir sampling) extrai uma amostra uniforme de k itens em uma única passagem com memória O(k), e o Misra-Gries rastreia heavy hitters determinísticos em O(1/epsilon) contadores.

## Derivação

Desdobre a definição. Os objetos, as variáveis e as relações descritas acima são fixados pelas hipóteses; aplicar a condição definidora a um estado arbitrário ou a uma instância finita produz a conclusão enunciada. Cada passo usa apenas as condições nomeadas no enunciado, de modo que nenhuma hipótese adicional é necessária.

## Exemplo resolvido

Um conjunto finito em Algoritmos de streaming: reservoir e Misra-Gries tem 14 elementos rotulados. Quantos subconjuntos de tamanho 3 ele contém?

A resposta é **364**. Escolher 3 elementos entre 14 dá o coeficiente binomial 14 escolhe 3, que é 364.

## Contraexemplo

Um contraexemplo para uma versão ampla demais de Algoritmos de streaming: reservoir e Misra-Gries remove uma das hipóteses de sua definição ou usa um estado em que a condição falha. Verificar tal instância mostra por que a hipótese é enunciada na definição e evita aplicar o resultado fora de seu escopo.

### Erro comum

Um erro comum em Algoritmos de streaming: reservoir e Misra-Gries é confundir a condição formal com uma paráfrase informal. Escreva as equações, os domínios e as hipóteses explicitamente antes de calcular ou concluir.

## Conceitos relacionados

Esta aula se baseia no esboço Count-Min para heavy hitters.
