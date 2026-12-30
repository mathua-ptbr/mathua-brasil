# Armazenamento esparso comprimido por colunas

O armazenamento esparso comprimido por colunas espelha o formato por linhas com os papéis trocados. Ele torna o acesso às colunas contíguo, o que se adequa aos núcleos orientados por colunas da fatoração esparsa.

## Layout

Os valores e os índices de linha são agrupados por coluna, e um vetor de ponteiros de comprimento n+1 marca onde cada coluna começa.

## Escolha de um formato

O formato por linhas se adequa a produtos linha a linha e a resoluções triangulares; o formato por colunas se adequa a atualizações de colunas e à fatoração. A conversão custa uma passagem pelos elementos não nulos.

## Armazenamento

A contagem é novamente \(2\,\mathrm{nnz}+n+1\), de modo que os formatos diferem no padrão de acesso, e não no tamanho.

Para verificar sua compreensão, agrupe os valores por coluna, associe o formato ao núcleo e conte os números armazenados.

Os dois formatos comprimidos guardam os mesmos números em uma ordem diferente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, e não uma aproximação.
