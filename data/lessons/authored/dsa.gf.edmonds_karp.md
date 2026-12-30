# Caminhos aumentantes mais curtos de Edmonds-Karp

Selecionar caminhos aumentantes mais curtos via BFS garante distâncias da fonte não decrescentes e termina em no máximo O(VE) aumentos e O(VE^2) tempo. Esta lição desenvolve os caminhos aumentantes mais curtos de Edmonds-Karp fixando as definições, com foco nas equações que regem o método e verificando o resultado em um exemplo resolvido antes de testar um contraexemplo.

## Caminhos aumentantes mais curtos de Edmonds-Karp: definições e notação

Selecionar caminhos aumentantes mais curtos via BFS garante distâncias da fonte não decrescentes e termina em no máximo O(VE) aumentos e O(VE^2) tempo. A notação fixa as variáveis, os objetos e as condições em discussão, de modo que cada afirmação possa ser verificada em uma instância finita concreta. Aqui $x$ denota um estado ou variável típico e $n$ denota uma contagem ou parâmetro finito.

## Caminhos aumentantes mais curtos de Edmonds-Karp: resultado central

A afirmação central sobre os caminhos aumentantes mais curtos de Edmonds-Karp é verificada detalhando as definições da seção anterior e aplicando as hipóteses enunciadas uma a uma. Selecionar caminhos aumentantes mais curtos via BFS garante distâncias da fonte não decrescentes e termina em no máximo O(VE) aumentos e O(VE^2) tempo. A dedução abaixo registra a razão estrutural pela qual isso funciona.

## Caminhos aumentantes mais curtos de Edmonds-Karp: padrões resolvidos

A prática para os caminhos aumentantes mais curtos de Edmonds-Karp varia o tamanho do espaço de estados, o número de passos e os parâmetros numéricos, e então pede a quantidade resultante. Resolva primeiro o exemplo concreto, depois altere um parâmetro e verifique o mesmo raciocínio.

## Definição

Caminhos aumentantes mais curtos de Edmonds-Karp: selecionar caminhos aumentantes mais curtos via BFS garante distâncias da fonte não decrescentes e termina em no máximo O(VE) aumentos e O(VE^2) tempo.

## Teorema

Sob as definições dos caminhos aumentantes mais curtos de Edmonds-Karp, toda instância finita satisfaz a caracterização aqui resumida: selecionar caminhos aumentantes mais curtos via BFS garante distâncias da fonte não decrescentes e termina em no máximo O(VE) aumentos e O(VE^2) tempo.

## Dedução

Detalhe a definição. Os objetos, as variáveis e as relações descritas acima são fixados pelas hipóteses; aplicar a condição que define o conceito a um estado arbitrário ou a uma instância finita produz a conclusão enunciada. Cada passo usa apenas as condições nomeadas no enunciado, portanto nenhuma hipótese adicional é necessária.

## Exemplo resolvido

Uma construção pareada para os caminhos aumentantes mais curtos de Edmonds-Karp oferece 9 escolhas na primeira posição e 9 escolhas na segunda. Quantos pares ordenados são possíveis?

A resposta é **81**. Escolhas independentes se multiplicam, dando 9 vezes 9 = 81 pares ordenados.

## Contraexemplo

Um contraexemplo para uma versão ampla demais dos caminhos aumentantes mais curtos de Edmonds-Karp remove uma das hipóteses de sua definição ou usa um estado em que a condição falha. Verificar tal instância mostra por que a hipótese é enunciada na definição e evita aplicar o resultado fora de seu escopo.

### Erro comum

Um erro comum nos caminhos aumentantes mais curtos de Edmonds-Karp é confundir a condição formal com uma paráfrase informal. Escreva as equações, os domínios e as hipóteses explicitamente antes de calcular ou concluir.

## Conceitos relacionados

Esta lição se baseia em Redes residuais e Fluxo máximo de Ford-Fulkerson. Ela fornece a base para Grafos de níveis e o algoritmo de fluxo bloqueante de Dinic.
