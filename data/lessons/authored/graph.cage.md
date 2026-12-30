# Gaiolas

Uma gaiola é o menor grafo regular de um dado grau e cintura. As gaiolas são as testemunhas extremas para o limitante de Moore.

## O limitante de Moore

Um grafo de grau mínimo \(r\) e cintura \(g\) tem pelo menos \(1+r+r(r-1)+\cdots+r(r-1)^{(g-3)/2}\) vértices quando \(g\) é ímpar, e um termo a menos quando \(g\) é par. O limitante conta a árvore em largura em torno de um vértice.

## Gaiolas conhecidas

O grafo de Petersen é a gaiola \((3,5)\) com dez vértices, o grafo de Heawood é a gaiola \((3,6)\) com catorze, e o grafo de McGee é a gaiola \((3,7)\) com vinte e quatro. A gaiola \((4,5)\) é o grafo de Robertson com dezenove vértices.

## Contagem de arestas

Uma gaiola é \(r\)-regular, então tem \(vr/2\) arestas para \(v\) vértices. A contagem de arestas é sempre um número inteiro, o que descarta uma suposta gaiola de ordem ímpar e grau ímpar.

Para verificar seu entendimento, some os níveis da árvore, nomeie a gaiola de Petersen e multiplique a ordem pelo grau.

O limitante de Moore é um argumento de contagem, e uma gaiola é o grafo que o atinge ou quase o atinge.
