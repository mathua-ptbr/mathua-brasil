# Otimalidade e redundância da codificação de Huffman

A codificação de Huffman constrói uma árvore binária de prefixos mesclando repetidamente os dois símbolos menos prováveis. O código resultante minimiza o comprimento esperado da palavra-código entre todos os códigos binários de prefixo, e sua redundância acima da entropia é sempre não negativa e menor que um bit.

## Algoritmo de Huffman e construção da árvore

Dadas as probabilidades da fonte $p_1,\dots,p_M$ com $M\ge 2$, crie uma folha para cada símbolo. Remova repetidamente os dois nós de menor peso, crie um pai cujo peso é a soma deles e insira-o, até que reste uma única raiz. Ler o caminho da raiz até cada folha fornece a palavra-código. O comprimento ponderado do caminho é igual à soma dos pesos de todos os nós internos, que também é igual à soma dos pesos das mesclagens. Empates nos dois menores pesos podem produzir árvores diferentes, mas o mesmo custo ótimo.

## Prova de otimalidade por argumento de troca

A otimalidade de Huffman segue por indução sobre o número de símbolos. Em qualquer árvore binária de prefixos ótima, os dois símbolos menos prováveis podem ser colocados na profundidade máxima como irmãos: trocar um símbolo mais profundo por um mais raso não pode aumentar o comprimento ponderado do caminho, e as duas folhas mais profundas podem ser tomadas como um par de irmãos sem aumentar o custo. Contrair esse par de irmãos em um único pseudo-símbolo com probabilidade $p_a+p_b$ reduz o problema a um com $M-1$ símbolos, cujo custo ótimo somado a $p_a+p_b$ é igual ao custo ótimo da árvore original. A mesclagem de Huffman realiza exatamente essa contração.

## Limites de redundância e fontes não diádicas

Seja $L_H$ o comprimento esperado de Huffman e $H$ a entropia da fonte. Combinando o limite de Shannon com a otimalidade, obtém-se
$$0\le L_H-H<1.$$
O limite inferior vem de McMillan e Gibbs, e o limite superior estrito vem do código de Shannon, que Huffman só pode melhorar. A igualdade $L_H=H$ vale quando os comprimentos ótimos são iguais a $-\log_2 p_i$, em particular quando todas as probabilidades são potências de $1/2$ com uma árvore completa. Para $M$ símbolos equiprováveis, a redundância tende a zero à medida que $M$ cresce por potências de dois.

## Teorema

Entre todos os códigos binários de prefixo para as probabilidades $p_1,\dots,p_M$, a codificação de Huffman minimiza o comprimento esperado da palavra-código $L$. Em qualquer árvore ótima, os dois símbolos menos prováveis podem ser colocados na profundidade máxima como irmãos por um argumento de troca que não pode aumentar o comprimento ponderado do caminho, e contrair esse par de irmãos fornece uma árvore sobre $M-1$ símbolos com probabilidade de pseudo-símbolo $p_a+p_b$. A indução sobre $M$ faz corresponder a contração à mesclagem de Huffman. Combinando a otimalidade com o limite do código de Shannon, obtém-se $0\le L_H-H<1$.

## Exemplo resolvido

Tome as probabilidades $(0,4;0,2;0,2;0,2)$. Mescle os dois menores pesos $0,2+0,2=0,4$, depois mescle $0,2+0,4=0,6$, e então mescle $0,4+0,6=1$. A soma dos pesos das mesclagens é $0,4+0,6+1=2$, que é o comprimento ponderado do caminho, logo $L_H=2$ bits. A entropia é
$$H=-0,4\log_2 0,4-3(0,2\log_2 0,2)=0,528771+1,393157=1,921928\text{ bits}.$$
Portanto, a redundância é $L_H-H=0,078072$ bits, que está entre zero e um. Um código resultante tem comprimentos 1 para o primeiro símbolo e 2, 3, 3 para os demais, dando $0,4\cdot 1+0,2\cdot 2+0,2\cdot 3+0,2\cdot 3=2$ bits.

## Contraexemplo

Para três símbolos equiprováveis, os comprimentos ótimos de palavras-código binárias são $(1,2,2)$ com comprimento esperado $5/3=1,666667$ bits, enquanto códigos de comprimento dois todos iguais dão 2 bits. A fonte de probabilidades iguais, portanto, não tem código ótimo com comprimentos iguais, porque uma árvore binária não pode ter exatamente três folhas na mesma profundidade. Escolher o código de comprimentos iguais é subótimo e refuta a intuição de que probabilidades iguais devem sempre receber comprimentos iguais.

### Erro comum

Um erro comum é mesclar os dois símbolos mais prováveis primeiro, o que produz uma árvore de prefixos válida cujo comprimento esperado excede o valor ótimo. Outro erro é parar as mesclagens quando restam apenas duas probabilidades e esquecer a mesclagem final da raiz que determina o bit do topo, causando somas de Kraft inválidas ou comprimentos esperados errados.

## Conceitos relacionados

Esta aula baseia-se em códigos de prefixo e Kraft-McMillan e prepara o caminho para Shannon-Fano-Elias e codificação aritmética.
