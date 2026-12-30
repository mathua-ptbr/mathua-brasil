# Criptografia ElGamal

A criptografia ElGamal randomiza uma troca de Diffie-Hellman. O remetente cria um expoente efêmero novo, e a chave privada do destinatário o remove.

## A chave pública

O destinatário publica um primo, um gerador e o gerador elevado ao expoente privado. Recuperar o expoente é o problema do logaritmo discreto.

## O texto cifrado

O remetente escolhe um expoente efêmero k e envia o gerador elevado a k. O segundo componente multiplica a mensagem pelo segredo compartilhado.

## A descriptografia

O destinatário eleva o primeiro componente ao expoente privado. Dividindo-o pelo segundo componente, resta a mensagem.

Para verificar seu entendimento, escolha um gerador, sorteie um expoente efêmero e eleve a primeira parte.

ElGamal é o Diffie-Hellman usado como um cadeado: o expoente efêmero torna cada texto cifrado diferente, mesmo para a mesma mensagem.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
