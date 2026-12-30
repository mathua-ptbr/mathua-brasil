# Integrais de linha

## Integrando ao longo de um caminho

Uma integral de linha soma uma quantidade ao longo de uma curva, em vez de ao longo de um intervalo. Escrevendo o caminho como \(x(t), y(t)\) com \(a \le t \le b\), a integral de um campo \((P, Q)\) é

\[\int_C P\,dx + Q\,dy = \int_a^b \left(P\,\frac{dx}{dt} + Q\,\frac{dy}{dt}\right) dt.\]

A direção do caminho importa: inverter o intervalo do parâmetro muda o sinal.

## Campos gradiente

Quando \((P, Q)\) é o gradiente de uma função \(f\), a integral é \(f\) calculada no ponto final menos o seu valor no ponto inicial. Para \((x, y)\), que é o gradiente de \((x^2 + y^2)/2\), a integral da origem até \((4, 6)\) é \((16 + 36)/2 = 26\).

O caminho nunca entra no cálculo, o que é todo o conteúdo do teorema fundamental para integrais de linha.

## Independência do caminho

Um campo é um gradiente exatamente quando é independente do caminho e, por Clairaut, isso acontece quando \(\partial P/\partial y = \partial Q/\partial x\). Quando o teste falha, um laço fechado pode retornar um valor não nulo, e esse número é o que o rotacional mede.
