# Fechos de Relações

## Fecho Reflexivo e Simétrico

Uma relação em um conjunto pode não ter uma propriedade de que precisamos. O fecho reflexivo adiciona exatamente os pares que faltam da forma (a, a), e nenhum outro.

O fecho simétrico adiciona o inverso de cada par que está presente. Se um par e seu inverso já estão ambos presentes, nada é adicionado para esse par.

Os fechos são as menores relações que contêm a original e satisfazem a propriedade exigida, e é por isso que nenhum par desnecessário é incluído.

## Fecho Transitivo

O fecho transitivo adiciona um par (a, c) sempre que existe um caminho de a até c pela relação original. É a relação de alcançabilidade do grafo dirigido correspondente.

Calculá-lo por composição repetida funciona para relações pequenas. O algoritmo de Warshall é o método sistemático padrão, e ele atualiza uma matriz de pares alcançáveis um vértice intermediário por vez.

O fecho transitivo é reflexivo apenas se todo vértice alcança a si mesmo, então os fechos reflexivo e transitivo são operações diferentes.

## Contando as Adições

Questões sobre fechos geralmente perguntam quantos pares devem ser adicionados, ou se um par específico pertence. A contagem é mais fácil comparando o conjunto original com o conjunto do fecho.

Para um fecho reflexivo em um conjunto de n elementos, a resposta é n menos o número de pares diagonais já presentes. Para um fecho simétrico, conte os pares cujo inverso está faltando.

Os fechos transitivos podem adicionar muitos pares de uma só vez, então liste os caminhos em vez de adivinhar.
