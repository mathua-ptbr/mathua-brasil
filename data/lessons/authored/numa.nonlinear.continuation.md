# Métodos de continuação

A continuação acompanha uma solução à medida que um parâmetro varia, usando cada solução como ponto de partida para a próxima. Ela transforma um problema global difícil em uma sequência de problemas locais fáceis.

## Predição e correção

Um preditor tangente estima o próximo ponto e a correção de Newton restaura a restrição. O controle adaptativo do passo reduz o passo perto de dobras.

## Avanço no parâmetro

Com passo h ao longo de um intervalo de parâmetro de comprimento L, são necessários pelo menos L/h passos. Cada passo custa uma ou duas resoluções de sistema linear.

## Dobras

Em um ponto de retorno, o ramo de solução se dobra para trás, de modo que o parâmetro não pode servir como variável de continuação. A continuação por comprimento de arco parametriza pela distância ao longo da curva.

Para verificar sua compreensão, use um preditor tangente, conte os passos e reconheça um ponto de retorno.

A continuação parte de uma solução conhecida e caminha até uma que não é conhecida.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
