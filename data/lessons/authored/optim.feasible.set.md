# Conjuntos viáveis e inviáveis

O conjunto viável é todo ponto que satisfaz todas as restrições ao mesmo tempo. Ele pode ser um único ponto, um segmento, um polígono, uma curva ou o conjunto vazio, e este último caso não é uma falha do solucionador, mas uma propriedade do modelo. Testar um ponto é a operação mais barata em otimização e a que detecta o maior número de erros.

## Testando um ponto

Substitua as coordenadas em cada restrição e registre se cada uma delas é satisfeita. Um ponto é viável somente quando todas são satisfeitas, incluindo as restrições de não negatividade das variáveis, que são fáceis de esquecer porque muitas vezes são escritas uma única vez no topo de um modelo. Informe a primeira restrição violada com seus valores à esquerda e à direita, pois é esse par que torna uma rejeição acionável.

## Encontrando o intervalo viável

Em uma variável, cada restrição linear se torna um limite, e o intervalo viável é a interseção desses limites. Resolva cada inequação para a variável, mantenha o limite inferior e o superior mais restritivos, e o intervalo é viável exatamente quando o limite inferior não excede o limite superior. Duas restrições que apontam em sentidos opostos produzem um intervalo vazio, que é a imagem unidimensional da inviabilidade.

## Decidindo a vacuidade

Um conjunto definido por inequações lineares é vazio quando as inequações se contradizem. Em uma variável, isso é uma comparação de limites. Em duas variáveis, é uma questão de saber se os semiplanos compartilham um ponto, o que pode ser decidido verificando os vértices ou por meio de um certificado de inviabilidade. Restrições de igualdade reduzem a dimensão, de modo que um par de igualdades paralelas com constantes diferentes é imediatamente vazio.

A viabilidade é uma questão separada da otimalidade. Um solucionador que informa que não há solução pode ter encontrado um conjunto viável vazio, e distinguir isso de uma falha numérica muda o que o modelador deve corrigir.
