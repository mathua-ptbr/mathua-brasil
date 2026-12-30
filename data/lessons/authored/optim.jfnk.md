# Newton-Krylov sem Jacobiano

Um passo de Newton precisa da ação do jacobiano sobre um vetor, não do jacobiano em si. Um método de Krylov precisa apenas dessa ação, e uma diferença finita do resíduo a fornece sem formar a matriz.

## O produto

O produto jacobiano-vetor é aproximado por uma diferença direcional do resíduo. O passo nessa diferença é pequeno e escalado em relação ao iterado, e nenhuma matriz é armazenada.

## O termo de forçamento

A resolução de Krylov é executada até uma tolerância que se aperta à medida que a iteração externa converge. Um passo de Newton inexato é suficiente perto da solução, e o termo de forçamento evita a resolução excessiva longe dela.

## Pré-condicionamento

Sem um pré-condicionador, a iteração de Krylov pode estagnar. Uma inversa aproximada barata é construída a partir de um jacobiano simplificado, e sua qualidade decide se o método é prático.

Para verificar seu entendimento, faça a diferença do resíduo, aperte com a convergência e construa uma inversa barata.

O Newton-Krylov sem Jacobiano substitui uma fatoração por uma sequência de avaliações do resíduo, e um pré-condicionador é o que mantém a sequência curta.
