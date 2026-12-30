# Métodos de acompanhamento de caminho

Um método de acompanhamento de caminho dá passos de Newton amortecidos para se manter próximo do caminho central enquanto o parâmetro de barreira decresce. Uma condição de vizinhança limita o quanto um ponto pode se afastar do caminho.

## A vizinhança

Um ponto está na vizinhança quando todo produto folga-multiplicador está entre um menos teta e um mais teta vezes mu. O limiar teta é pequeno, frequentemente um décimo.

## O passo amortecido

Um passo de Newton completo pode sair da vizinhança. O método escala o passo pelo maior fator que mantém todo produto dentro dos limites.

## A redução

Após um passo, o parâmetro se torna sigma vezes mu, com sigma menor que um. A folga cai aproximadamente pelo mesmo fator, de modo que o número de iterações cresce com o logaritmo da precisão exigida.

Para verificar seu entendimento, calcule um limite inferior do produto, compare um produto com o limite e aplique o fator de redução.

O acompanhamento de caminho é a face prática do caminho central: uma vizinhança, um passo de Newton amortecido e uma redução fixa.
