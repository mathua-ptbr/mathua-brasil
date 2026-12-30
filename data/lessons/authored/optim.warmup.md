# Aquecimento da taxa de aprendizado

Métodos adaptativos constroem suas estatísticas a partir dos primeiros gradientes, que podem ser ruidosos. O aquecimento começa com uma taxa pequena e a aumenta para que essas estatísticas se estabilizem antes que passos completos sejam dados.

## Aquecimento linear

A taxa sobe linearmente de perto de zero até seu alvo ao longo de um número fixo de passos. A rampa é curta em relação ao treinamento e evita um passo inicial grande causado por um denominador mal escalonado.

## Por que ajuda

Os segundos momentos iniciais são estimados a partir de poucas amostras e podem ser muito pequenos, o que produz passos grandes. O aquecimento mantém o produto entre taxa e passo moderado até que as estimativas melhorem.

## O custo

O aquecimento gasta passos a uma taxa reduzida. Uma rampa longa demais desperdiça orçamento, e uma rampa curta demais não protege as estatísticas, então o comprimento costuma ser uma fração pequena da execução.

Para verificar seu entendimento, faça a rampa a partir de zero, estabilize as estatísticas iniciais e gaste passos reduzidos.

O aquecimento é uma medida de segurança para o escalonamento adaptativo, e não um dispositivo de convergência, e é mais valioso quando os gradientes iniciais são grandes ou esparsos.
