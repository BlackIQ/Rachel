# Libs
from sqlalchemy.orm import DeclarativeBase  # SQLAlchemy ORM

# Application
from base.mixins import IdMixin, TimestampMixin, SoftDeleteMixin  # Base: Mixins


# Base: ModelSchem
class BaseModel(
    IdMixin,
    TimestampMixin,
    SoftDeleteMixin,
    DeclarativeBase,
):
    pass
