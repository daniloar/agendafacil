# Feature Specification: Reserva de Slot de Consulta (F01)

**Feature Branch**: `001-reserva-slot-consulta`

**Created**: 2026-05-26

**Status**: Draft

**Input**: Paciente escolhe médico, data e slot disponível. Sistema aplica soft lock de 10 minutos via UPDATE atômico com WHERE status='available'. Se confirmado dentro do prazo: slot muda para confirmed. Se não confirmar: job de expiração libera automaticamente. Dois pacientes podem tentar o mesmo slot simultaneamente — apenas um deve ter sucesso, o outro recebe ErrSlotUnavailable. Retry automático se reserva existente já expirou.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Reserva bem-sucedida de slot (Priority: P1)

O paciente navega pela agenda do médico, escolhe uma data e seleciona um horário disponível. O sistema reserva o slot por 10 minutos para que o paciente possa confirmar o agendamento.

**Why this priority**: Fluxo principal da feature. Sem ele, nenhum agendamento é possível.

**Independent Test**: Pode ser testado criando um slot disponível, solicitando reserva e verificando que o slot fica indisponível para outros pacientes por 10 minutos.

**Acceptance Scenarios**:

1. **Given** um slot com status disponível, **When** o paciente solicita a reserva, **Then** o slot fica bloqueado para esse paciente por exatamente 10 minutos e nenhum outro paciente consegue reservar o mesmo slot nesse período.
2. **Given** um slot bloqueado para o paciente, **When** o paciente confirma dentro do prazo de 10 minutos, **Then** o slot muda para o status confirmado e o agendamento é registrado definitivamente.
3. **Given** um slot bloqueado para o paciente, **When** o prazo de 10 minutos expira sem confirmação, **Then** o slot volta automaticamente ao status disponível para outros pacientes.

---

### User Story 2 - Conflito de reserva simultânea (Priority: P1)

Dois pacientes tentam reservar o mesmo slot ao mesmo tempo. Apenas um deve conseguir; o outro recebe uma mensagem clara de que o horário não está mais disponível.

**Why this priority**: Requisito crítico de integridade — falha aqui resulta em agendamentos duplicados para o mesmo médico.

**Independent Test**: Pode ser testado disparando duas requisições simultâneas para o mesmo slot e verificando que exatamente uma tem sucesso e a outra retorna erro de slot indisponível.

**Acceptance Scenarios**:

1. **Given** um slot disponível e dois pacientes tentando reservá-lo simultaneamente, **When** ambas as requisições chegam ao mesmo tempo, **Then** exatamente uma reserva é criada e a outra requisição recebe o erro "slot indisponível".
2. **Given** que a reserva falhou por conflito, **When** o paciente recebe o erro, **Then** o sistema apresenta mensagem clara indicando que o horário foi ocupado por outro paciente.

---

### User Story 3 - Retry automático em reserva expirada (Priority: P2)

Se o paciente tenta reservar um slot que estava bloqueado por outro paciente mas cuja reserva já expirou, o sistema deve automaticamente tentar a reserva novamente sem exigir ação adicional do usuário.

**Why this priority**: Melhoria de experiência — evita que o paciente precise tentar manualmente após uma reserva expirar.

**Independent Test**: Pode ser testado criando um slot com reserva expirada (prazo de 10 min vencido sem confirmação) e verificando que nova requisição de reserva tem sucesso automaticamente.

**Acceptance Scenarios**:

1. **Given** um slot com reserva expirada (não confirmada dentro do prazo), **When** um novo paciente tenta reservar esse slot, **Then** o sistema aceita a reserva automaticamente sem erro.
2. **Given** que o retry automático ocorreu, **When** a reserva é concluída, **Then** o fluxo continua normalmente para a etapa de confirmação.
3. **Given** que `TryReserve` retorna `ErrSlotUnavailable` e `reserved_until >= now` (lock ainda válido), **When** o sistema avalia o retry, **Then** retorna `ErrSlotUnavailable` imediatamente sem segunda tentativa.
4. **Given** que `TryReserve` retorna `ErrSlotUnavailable` e `reserved_until < now` (lock expirado), **When** o sistema executa a segunda tentativa, **Then** a reserva tem sucesso (slot liberado entre leitura e escrita).
5. **Given** que a segunda tentativa também falha (race condition confirmada), **When** não há mais tentativas disponíveis, **Then** o sistema retorna `ErrSlotUnavailable` ao chamador.

---

### Edge Cases

- O que acontece se o paciente tenta confirmar após os 10 minutos expirarem? O sistema deve informar que a reserva expirou e oferecer nova tentativa.
- O que acontece se o job de expiração falhar e o slot ficar preso no status bloqueado? O sistema deve ter mecanismo de recuperação ou alerta.
- O que acontece se o mesmo paciente tenta reservar o mesmo slot duas vezes? O sistema deve retornar erro indicando reserva já existente.
- O que acontece se o médico não tiver slots disponíveis para a data selecionada? O sistema deve apresentar mensagem clara de indisponibilidade.
- O que acontece quando `TryReserve` retorna `ErrSlotUnavailable` e `reserved_until >= now`? Retorna `ErrSlotUnavailable` imediatamente — sem retry (lock ainda válido).
- O que acontece quando `TryReserve` retorna `ErrSlotUnavailable` e `reserved_until < now`? Executa segunda tentativa — lock expirou, slot pode ter sido liberado. Máximo 2 tentativas no total.
- O que acontece se a segunda tentativa também falhar? Race condition confirmada; retorna `ErrSlotUnavailable` sem novas tentativas.

## Clarifications

### Session 2026-05-26

- Q: Comportamento de retry quando `TryReserve` retorna `ErrSlotUnavailable` → A: Verificar `reserved_until`: se `< now` (expirado), executar segunda tentativa; se `>= now` (válido), retornar `ErrSlotUnavailable` imediatamente. Máximo 2 tentativas no total. Segunda falha = race condition confirmada, retornar `ErrSlotUnavailable`.
- Q: Observabilidade do retry → A: Log estruturado nível DEBUG/INFO com `attempt`, `slot_id`, `reserved_until`, resultado de cada tentativa.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE permitir ao paciente visualizar slots disponíveis de um médico para uma data específica.
- **FR-002**: O sistema DEVE bloquear um slot por 10 minutos quando um paciente o seleciona, garantindo que nenhum outro paciente possa reservá-lo durante esse período.
- **FR-003**: O bloqueio de slot DEVE ser executado de forma atômica — se dois pacientes tentarem simultaneamente, apenas um terá sucesso.
- **FR-004**: O sistema DEVE retornar erro "slot indisponível" ao segundo paciente quando o slot já estiver bloqueado por outro.
- **FR-005**: O sistema DEVE confirmar definitivamente o agendamento quando o paciente confirmar dentro do prazo de 10 minutos.
- **FR-006**: O sistema DEVE liberar automaticamente o slot bloqueado quando o prazo de 10 minutos expirar sem confirmação, sem intervenção manual.
- **FR-007**: O sistema DEVE realizar retry automático de reserva quando `TryReserve` retornar `ErrSlotUnavailable` e `reserved_until < now` (lock expirado), executando no máximo 2 tentativas no total.
- **FR-007a**: Se `reserved_until >= now` (lock ainda válido), o sistema DEVE retornar `ErrSlotUnavailable` imediatamente, sem retry.
- **FR-007b**: Se a segunda tentativa falhar (race condition), o sistema DEVE retornar `ErrSlotUnavailable` ao chamador sem novas tentativas.
- **FR-007c**: O sistema DEVE registrar log estruturado (nível DEBUG/INFO) a cada tentativa de retry, incluindo: número da tentativa, `slot_id`, `reserved_until` e resultado.
- **FR-008**: O sistema DEVE garantir que um médico nunca tenha dois agendamentos confirmados para o mesmo slot de horário.

### Key Entities

- **Slot de Consulta**: Representa um horário disponível na agenda de um médico. Possui estado (disponível, bloqueado, confirmado), prazo de expiração do bloqueio e referência ao paciente que o reservou.
- **Reserva**: Registro temporário de intenção de agendamento. Criada no momento do bloqueio, convertida em agendamento confirmado ou descartada na expiração.
- **Médico**: Profissional de saúde cuja agenda contém os slots. Identificado no momento da busca pelo paciente.
- **Paciente**: Usuário que inicia o fluxo de reserva, seleciona médico, data e slot.
- **Agendamento**: Registro permanente criado após confirmação bem-sucedida dentro do prazo.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Em cenário de alta concorrência com múltiplos pacientes tentando o mesmo slot simultaneamente, 100% dos slots permanecem sem duplicidade de agendamentos confirmados.
- **SC-002**: O bloqueio de slot após seleção pelo paciente ocorre em menos de 2 segundos em condições normais de uso.
- **SC-003**: Slots bloqueados são liberados automaticamente dentro de 60 segundos após o vencimento do prazo de 10 minutos, sem intervenção manual.
- **SC-004**: Menos de 1% das tentativas de reserva resultam em erros inesperados (excluindo erros esperados como "slot indisponível").
- **SC-005**: O paciente conclui o fluxo completo de reserva e confirmação em menos de 3 minutos.

## Assumptions

- Pacientes estão autenticados no sistema antes de iniciar o fluxo de reserva.
- A interface de seleção de médico, data e slot já existe ou será criada em feature separada; esta spec cobre apenas a lógica de reserva e confirmação do slot.
- O job de expiração de reservas é executado com frequência suficiente para garantir liberação dentro do prazo definido no SC-003.
- Um paciente pode ter apenas uma reserva ativa (bloqueada) por vez; múltiplas reservas simultâneas pelo mesmo paciente estão fora do escopo desta feature.
- Notificações ao paciente (e-mail, SMS) sobre confirmação ou expiração estão fora do escopo desta feature.
- Cancelamento de agendamentos já confirmados está fora do escopo desta feature.
